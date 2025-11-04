package updater

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/sirupsen/logrus"
)

// ProcessManager handles running process detection and management
type ProcessManager struct {
	processCheckers map[string]func(string) ([]int, error)
}

// NewProcessManager creates a new process manager
func NewProcessManager() *ProcessManager {
	pm := &ProcessManager{
		processCheckers: make(map[string]func(string) ([]int, error)),
	}
	
	// Register platform-specific process checkers
	if runtime.GOOS == "windows" {
		pm.processCheckers["windows"] = pm.findWindowsProcesses
	} else {
		pm.processCheckers["unix"] = pm.findUnixProcesses
	}
	
	return pm
}

// IsProcessRunning checks if a process with the given executable name is running
func (pm *ProcessManager) IsProcessRunning(executablePath string) (bool, []int, error) {
	execName := filepath.Base(executablePath)
	
	var checker func(string) ([]int, error)
	if runtime.GOOS == "windows" {
		checker = pm.processCheckers["windows"]
	} else {
		checker = pm.processCheckers["unix"]
	}
	
	if checker == nil {
		return false, nil, fmt.Errorf("process checking not supported on %s", runtime.GOOS)
	}
	
	pids, err := checker(execName)
	if err != nil {
		return false, nil, err
	}
	
	return len(pids) > 0, pids, nil
}

// findWindowsProcesses finds running processes on Windows
func (pm *ProcessManager) findWindowsProcesses(execName string) ([]int, error) {
	// Use tasklist command to find processes
	cmd := exec.Command("tasklist", "/FO", "CSV", "/NH")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run tasklist: %w", err)
	}
	
	var pids []int
	lines := strings.Split(string(output), "\n")
	
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line), strings.ToLower(execName)) {
			// Parse CSV format: "name","pid","session","memory"
			parts := strings.Split(line, ",")
			if len(parts) >= 2 {
				pidStr := strings.Trim(parts[1], "\"")
				if pid, err := parseInt(pidStr); err == nil {
					pids = append(pids, pid)
				}
			}
		}
	}
	
	return pids, nil
}

// findUnixProcesses finds running processes on Unix-like systems
func (pm *ProcessManager) findUnixProcesses(execName string) ([]int, error) {
	cmd := exec.Command("pgrep", "-f", execName)
	output, err := cmd.Output()
	if err != nil {
		// pgrep returns 1 if no processes found, which is not an error for us
		if exitError, ok := err.(*exec.ExitError); ok && exitError.ExitCode() == 1 {
			return []int{}, nil
		}
		return nil, fmt.Errorf("failed to run pgrep: %w", err)
	}
	
	var pids []int
	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	
	for _, line := range lines {
		if line != "" {
			if pid, err := parseInt(line); err == nil {
				pids = append(pids, pid)
			}
		}
	}
	
	return pids, nil
}

// WaitForProcessesToStop waits for the specified processes to stop
func (pm *ProcessManager) WaitForProcessesToStop(pids []int, timeout time.Duration) error {
	start := time.Now()
	
	for time.Since(start) < timeout {
		allStopped := true
		
		for _, pid := range pids {
			if pm.isProcessAlive(pid) {
				allStopped = false
				break
			}
		}
		
		if allStopped {
			return nil
		}
		
		time.Sleep(500 * time.Millisecond)
	}
	
	return fmt.Errorf("timeout waiting for processes to stop")
}

// isProcessAlive checks if a process with given PID is still running
func (pm *ProcessManager) isProcessAlive(pid int) bool {
	if runtime.GOOS == "windows" {
		// On Windows, try to open the process
		handle, err := syscall.OpenProcess(syscall.PROCESS_QUERY_INFORMATION, false, uint32(pid))
		if err != nil {
			return false
		}
		syscall.CloseHandle(handle)
		return true
	} else {
		// On Unix, send signal 0 to check if process exists
		process, err := os.FindProcess(pid)
		if err != nil {
			return false
		}
		err = process.Signal(syscall.Signal(0))
		return err == nil
	}
}

// TerminateProcesses attempts to gracefully terminate the specified processes
func (pm *ProcessManager) TerminateProcesses(pids []int, graceful bool) error {
	for _, pid := range pids {
		if err := pm.terminateProcess(pid, graceful); err != nil {
			logrus.Warnf("Failed to terminate process %d: %v", pid, err)
		}
	}
	return nil
}

// terminateProcess terminates a single process
func (pm *ProcessManager) terminateProcess(pid int, graceful bool) error {
	process, err := os.FindProcess(pid)
	if err != nil {
		return fmt.Errorf("failed to find process %d: %w", pid, err)
	}
	
	if graceful {
		// Try graceful termination first
		if runtime.GOOS == "windows" {
			// On Windows, there's no SIGTERM, so we use SIGKILL
			return process.Kill()
		} else {
			// On Unix, send SIGTERM for graceful shutdown
			return process.Signal(syscall.SIGTERM)
		}
	} else {
		// Force kill
		return process.Kill()
	}
}

// Helper function to parse integer from string
func parseInt(s string) (int, error) {
	var result int
	_, err := fmt.Sscanf(s, "%d", &result)
	return result, err
}