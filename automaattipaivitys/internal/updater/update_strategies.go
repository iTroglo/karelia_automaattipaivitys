package updater

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"automaattipaivitys/internal/config"

	"github.com/sirupsen/logrus"
)

// UpdateStrategy defines how to handle updates for running processes
type UpdateStrategy int

const (
	// StrategyReplace - Direct replacement (fails if process is running)
	StrategyReplace UpdateStrategy = iota
	
	// StrategyStopAndReplace - Stop process, replace, restart
	StrategyStopAndReplace
	
	// StrategyStagedUpdate - Stage files and apply on next restart
	StrategyStagedUpdate
	
	// StrategyRename - Rename current, place new, let process restart itself
	StrategyRename
	
	// StrategyService - Update Windows service (stop, replace, start)
	StrategyService
)

// UpdateHandler manages the update process for running applications
type UpdateHandler struct {
	processManager *ProcessManager
	strategy       UpdateStrategy
	config         *config.Config
}

// NewUpdateHandler creates a new update handler
func NewUpdateHandler(cfg *config.Config, strategy UpdateStrategy) *UpdateHandler {
	return &UpdateHandler{
		processManager: NewProcessManager(),
		strategy:       strategy,
		config:         cfg,
	}
}

// UpdateRunningProgram handles updating a program that might be running
func (uh *UpdateHandler) UpdateRunningProgram(update *UpdateInfo, localPath string) error {
	targetPath := update.LocalFile.Path
	
	// Check if the target process is running
	isRunning, pids, err := uh.processManager.IsProcessRunning(targetPath)
	if err != nil {
		return fmt.Errorf("failed to check if process is running: %w", err)
	}
	
	if !isRunning {
		// Process is not running, use normal update
		logrus.Infof("Process %s is not running, using normal update", filepath.Base(targetPath))
		return uh.performNormalUpdate(update, localPath)
	}
	
	logrus.Infof("Process %s is running (PIDs: %v), using strategy: %s", 
		filepath.Base(targetPath), pids, uh.getStrategyName())
	
	switch uh.strategy {
	case StrategyReplace:
		return uh.strategyReplace(update, localPath)
	case StrategyStopAndReplace:
		return uh.strategyStopAndReplace(update, localPath, pids)
	case StrategyStagedUpdate:
		return uh.strategyStagedUpdate(update, localPath)
	case StrategyRename:
		return uh.strategyRename(update, localPath)
	case StrategyService:
		return uh.strategyService(update, localPath)
	default:
		return fmt.Errorf("unknown update strategy: %d", uh.strategy)
	}
}

// Strategy 1: Direct replacement (will fail if process is running)
func (uh *UpdateHandler) strategyReplace(update *UpdateInfo, localPath string) error {
	logrus.Info("Attempting direct file replacement")
	return uh.performNormalUpdate(update, localPath)
}

// Strategy 2: Stop process, replace file, restart
func (uh *UpdateHandler) strategyStopAndReplace(update *UpdateInfo, localPath string, pids []int) error {
	logrus.Info("Stopping processes before update")
	
	// Stop the processes
	if err := uh.processManager.TerminateProcesses(pids, true); err != nil {
		logrus.Warnf("Failed to terminate processes gracefully: %v", err)
	}
	
	// Wait for processes to stop
	if err := uh.processManager.WaitForProcessesToStop(pids, 30*time.Second); err != nil {
		logrus.Warnf("Processes didn't stop gracefully, force killing")
		uh.processManager.TerminateProcesses(pids, false)
		time.Sleep(2 * time.Second)
	}
	
	// Perform the update
	if err := uh.performNormalUpdate(update, localPath); err != nil {
		return fmt.Errorf("failed to update after stopping process: %w", err)
	}
	
	// Optionally restart the process (this would need additional configuration)
	logrus.Info("Update completed. Process needs to be manually restarted.")
	return nil
}

// Strategy 3: Staged update - place files in staging area for next restart
func (uh *UpdateHandler) strategyStagedUpdate(update *UpdateInfo, localPath string) error {
	logrus.Info("Using staged update strategy")
	
	targetPath := update.LocalFile.Path
	stagingDir := filepath.Join(filepath.Dir(targetPath), ".update_staging")
	
	// Create staging directory
	if err := os.MkdirAll(stagingDir, 0755); err != nil {
		return fmt.Errorf("failed to create staging directory: %w", err)
	}
	
	// Download to staging area
	stagingFile := filepath.Join(stagingDir, filepath.Base(targetPath))
	tempUpdate := *update
	tempUpdate.LocalFile = &LocalFileInfo{
		Name: filepath.Base(stagingFile),
		Path: stagingFile,
	}
	
	if err := uh.performNormalUpdate(&tempUpdate, stagingDir); err != nil {
		return fmt.Errorf("failed to download to staging area: %w", err)
	}
	
	// Create update script
	scriptPath := filepath.Join(stagingDir, "apply_update.bat")
	if err := uh.createUpdateScript(scriptPath, stagingFile, targetPath); err != nil {
		return fmt.Errorf("failed to create update script: %w", err)
	}
	
	logrus.Infof("Update staged in %s. Run apply_update.bat after stopping the application.", stagingDir)
	return nil
}

// Strategy 4: Rename current file, place new file
func (uh *UpdateHandler) strategyRename(update *UpdateInfo, localPath string) error {
	logrus.Info("Using rename strategy")
	
	targetPath := update.LocalFile.Path
	backupPath := targetPath + ".old"
	
	// Try to rename the current file
	if err := os.Rename(targetPath, backupPath); err != nil {
		return fmt.Errorf("failed to rename current file: %w", err)
	}
	
	// Download new file
	if err := uh.performNormalUpdate(update, localPath); err != nil {
		// Restore original file on failure
		os.Rename(backupPath, targetPath)
		return fmt.Errorf("failed to download new file: %w", err)
	}
	
	logrus.Infof("Update completed using rename strategy. Old file backed up as %s", backupPath)
	return nil
}

// Strategy 5: Windows service update
func (uh *UpdateHandler) strategyService(update *UpdateInfo, localPath string) error {
	logrus.Info("Using Windows service update strategy")
	
	serviceName := uh.getServiceName(update.LocalFile.Path)
	if serviceName == "" {
		return fmt.Errorf("could not determine service name for %s", update.LocalFile.Path)
	}
	
	// Stop service
	if err := uh.stopWindowsService(serviceName); err != nil {
		return fmt.Errorf("failed to stop service %s: %w", serviceName, err)
	}
	
	// Wait a bit for service to fully stop
	time.Sleep(5 * time.Second)
	
	// Perform update
	if err := uh.performNormalUpdate(update, localPath); err != nil {
		// Try to restart service even if update failed
		uh.startWindowsService(serviceName)
		return fmt.Errorf("failed to update service file: %w", err)
	}
	
	// Start service
	if err := uh.startWindowsService(serviceName); err != nil {
		return fmt.Errorf("failed to start service %s after update: %w", serviceName, err)
	}
	
	logrus.Infof("Service %s updated and restarted successfully", serviceName)
	return nil
}

// Helper methods

func (uh *UpdateHandler) performNormalUpdate(update *UpdateInfo, localPath string) error {
	// This calls the existing download logic
	updater := New(uh.config, false)
	return updater.downloadSingleFile(update, localPath)
}

func (uh *UpdateHandler) getStrategyName() string {
	switch uh.strategy {
	case StrategyReplace:
		return "Direct Replace"
	case StrategyStopAndReplace:
		return "Stop and Replace"
	case StrategyStagedUpdate:
		return "Staged Update"
	case StrategyRename:
		return "Rename Strategy"
	case StrategyService:
		return "Service Update"
	default:
		return "Unknown"
	}
}

func (uh *UpdateHandler) createUpdateScript(scriptPath, stagingFile, targetPath string) error {
	script := fmt.Sprintf(`@echo off
echo Applying staged update...
echo Stopping application if running...
taskkill /F /IM "%s" 2>nul
timeout /t 2 /nobreak >nul
echo Backing up current file...
if exist "%s" move "%s" "%s.backup"
echo Installing new version...
move "%s" "%s"
echo Update completed!
echo You can now restart the application.
pause
`, filepath.Base(targetPath), targetPath, targetPath, targetPath, stagingFile, targetPath)

	return os.WriteFile(scriptPath, []byte(script), 0755)
}

func (uh *UpdateHandler) getServiceName(execPath string) string {
	// This would need to be configured per application
	// For now, return empty string
	return ""
}

func (uh *UpdateHandler) stopWindowsService(serviceName string) error {
	// Implementation would use Windows service control APIs
	return fmt.Errorf("Windows service control not implemented")
}

func (uh *UpdateHandler) startWindowsService(serviceName string) error {
	// Implementation would use Windows service control APIs
	return fmt.Errorf("Windows service control not implemented")
}