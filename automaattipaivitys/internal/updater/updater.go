package updater

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"automaattipaivitys/internal/config"

	"github.com/sirupsen/logrus"
)

// Updater handles the update process
type Updater struct {
	config        *config.Config
	client        *http.Client
	dryRun        bool
	updateHandler *UpdateHandler
}

// New creates a new updater instance
func New(cfg *config.Config, dryRun bool) *Updater {
	client := &http.Client{
		Timeout: time.Duration(cfg.Timeout) * time.Second,
	}

	// Default to staged update strategy for safety
	updateHandler := NewUpdateHandler(cfg, StrategyStagedUpdate)

	return &Updater{
		config:        cfg,
		client:        client,
		dryRun:        dryRun,
		updateHandler: updateHandler,
	}
}

// Run executes the complete update process
func (u *Updater) Run(localPath string) error {
	logrus.Info("Starting update process...")

	if u.dryRun {
		logrus.Info("Running in dry-run mode - no files will be downloaded")
	}

	// Get local files
	localFiles, err := u.scanLocalFiles(localPath)
	if err != nil {
		return fmt.Errorf("failed to scan local files: %w", err)
	}

	logrus.Infof("Found %d local files to check", len(localFiles))

	// Check each server for updates
	var totalUpdates int
	for _, server := range u.config.Servers {
		logrus.Infof("Checking server: %s", server.Name)

		updates, err := u.checkServerForUpdates(server, localFiles)
		if err != nil {
			logrus.Errorf("Failed to check server %s: %v", server.Name, err)
			continue
		}

		if len(updates) > 0 {
			logrus.Infof("Found %d updates on server %s", len(updates), server.Name)
			
			if !u.dryRun {
				if err := u.downloadUpdates(server, updates, localPath); err != nil {
					logrus.Errorf("Failed to download updates from server %s: %v", server.Name, err)
					continue
				}
			}
			
			totalUpdates += len(updates)
		}
	}

	if u.dryRun {
		logrus.Infof("Dry run completed. %d files would be updated", totalUpdates)
	} else {
		logrus.Infof("Update process completed. %d files updated", totalUpdates)
	}

	return nil
}

// checkServerForUpdates checks a server for available updates
func (u *Updater) checkServerForUpdates(server config.ServerConfig, localFiles map[string]*LocalFileInfo) ([]*UpdateInfo, error) {
	var updates []*UpdateInfo

	// Check EXE files if enabled
	if u.config.FileTypes.IncludeEXE {
		exeUpdates, err := u.checkFileType(server, "exe", localFiles)
		if err != nil {
			return nil, fmt.Errorf("failed to check EXE files: %w", err)
		}
		updates = append(updates, exeUpdates...)
	}

	// Check XML files if enabled
	if u.config.FileTypes.IncludeXML {
		xmlUpdates, err := u.checkFileType(server, "xml", localFiles)
		if err != nil {
			return nil, fmt.Errorf("failed to check XML files: %w", err)
		}
		updates = append(updates, xmlUpdates...)
	}

	return updates, nil
}

// checkFileType checks for updates for a specific file type
func (u *Updater) checkFileType(server config.ServerConfig, fileType string, localFiles map[string]*LocalFileInfo) ([]*UpdateInfo, error) {
	manifestURL := server.GetManifestURL(fileType, u.config.EnableBeta)
	if manifestURL == "" {
		logrus.Debugf("No folder configured for %s files on server %s", fileType, server.Name)
		return nil, nil
	}

	logrus.Debugf("Fetching manifest from: %s", manifestURL)

	manifest, err := u.fetchManifest(manifestURL, server)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch manifest: %w", err)
	}

	var updates []*UpdateInfo

	for _, serverFile := range manifest.Files {
		// Check if we have this file locally
		localFile, exists := localFiles[strings.ToLower(serverFile.Name)]
		
		// If file doesn't exist locally, it's a new file to download
		if !exists {
			logrus.Infof("New file available: %s (version %s)", serverFile.Name, serverFile.Version)
			updates = append(updates, &UpdateInfo{
				LocalFile:  nil,
				ServerFile: &serverFile,
				Server:     &server,
				FileType:   fileType,
				IsNew:      true,
			})
			continue
		}

		// Compare versions
		if u.shouldUpdate(localFile, &serverFile) {
			logrus.Infof("Update available for %s: %s -> %s", 
				serverFile.Name, localFile.Version, serverFile.Version)
			updates = append(updates, &UpdateInfo{
				LocalFile:  localFile,
				ServerFile: &serverFile,
				Server:     &server,
				FileType:   fileType,
				IsNew:      false,
			})
		}
	}

	return updates, nil
}

// fetchManifest fetches the file manifest from a server
func (u *Updater) fetchManifest(url string, server config.ServerConfig) (*config.ServerManifest, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	// Add authentication if configured
	if server.Username != "" && server.Password != "" {
		req.SetBasicAuth(server.Username, server.Password)
	}

	// Set user agent
	req.Header.Set("User-Agent", "Automaattipaivitys/1.0")

	resp, err := u.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var manifest config.ServerManifest
	if err := json.NewDecoder(resp.Body).Decode(&manifest); err != nil {
		return nil, err
	}

	return &manifest, nil
}

// shouldUpdate determines if a local file should be updated based on version comparison
func (u *Updater) shouldUpdate(localFile *LocalFileInfo, serverFile *config.FileInfo) bool {
	// If we can't determine local version, assume update is needed
	if localFile.Version == "" {
		return true
	}

	// If server doesn't provide version info, compare by size or timestamp
	if serverFile.Version == "" {
		return localFile.Size != serverFile.Size
	}

	// Compare versions (simple string comparison for now)
	// You might want to implement semantic version comparison here
	return localFile.Version != serverFile.Version
}

// UpdateInfo represents information about a pending update
type UpdateInfo struct {
	LocalFile  *LocalFileInfo
	ServerFile *config.FileInfo
	Server     *config.ServerConfig
	FileType   string
	IsNew      bool
}

// LocalFileInfo represents information about a local file
type LocalFileInfo struct {
	Name     string
	Path     string
	Version  string
	Size     int64
	ModTime  time.Time
}

// getFileExtension returns the file extension without the dot
func getFileExtension(filename string) string {
	ext := filepath.Ext(filename)
	if len(ext) > 0 {
		return strings.ToLower(ext[1:]) // Remove the dot
	}
	return ""
}