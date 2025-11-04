package updater

import (
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"automaattipaivitys/internal/config"

	"github.com/sirupsen/logrus"
)

// downloadUpdates downloads all pending updates
func (u *Updater) downloadUpdates(server config.ServerConfig, updates []*UpdateInfo, localPath string) error {
	for _, update := range updates {
		if err := u.downloadSingleFile(update, localPath); err != nil {
			return fmt.Errorf("failed to download %s: %w", update.ServerFile.Name, err)
		}
	}
	return nil
}

// downloadSingleFile downloads a single file with retry logic
func (u *Updater) downloadSingleFile(update *UpdateInfo, localPath string) error {
	var lastErr error
	
	for attempt := 1; attempt <= u.config.RetryAttempts; attempt++ {
		if attempt > 1 {
			logrus.Infof("Retry attempt %d/%d for %s", attempt, u.config.RetryAttempts, update.ServerFile.Name)
			time.Sleep(time.Duration(attempt) * time.Second) // Exponential backoff
		}

		if err := u.performDownload(update, localPath); err != nil {
			lastErr = err
			logrus.Warnf("Download attempt %d failed for %s: %v", attempt, update.ServerFile.Name, err)
			continue
		}

		// Download successful
		return nil
	}

	return fmt.Errorf("failed after %d attempts: %w", u.config.RetryAttempts, lastErr)
}

// performDownload performs the actual file download
func (u *Updater) performDownload(update *UpdateInfo, localPath string) error {
	// Construct download URL
	downloadURL := update.Server.GetFileURL(update.ServerFile.Name, update.FileType, u.config.EnableBeta)
	if downloadURL == "" {
		return fmt.Errorf("could not construct download URL")
	}

	logrus.Infof("Downloading %s from %s", update.ServerFile.Name, downloadURL)

	// Create HTTP request
	req, err := http.NewRequest("GET", downloadURL, nil)
	if err != nil {
		return err
	}

	// Add authentication if configured
	if update.Server.Username != "" && update.Server.Password != "" {
		req.SetBasicAuth(update.Server.Username, update.Server.Password)
	}

	req.Header.Set("User-Agent", "Automaattipaivitys/1.0")

	// Perform request
	resp, err := u.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	// Determine target file path
	var targetPath string
	if update.IsNew {
		// New file - place in local path
		targetPath = filepath.Join(localPath, update.ServerFile.Name)
	} else {
		// Update existing file - use existing path
		targetPath = update.LocalFile.Path
	}

	// Create temporary file for download
	tempPath := targetPath + ".tmp"
	
	// Ensure directory exists
	if err := os.MkdirAll(filepath.Dir(tempPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Create temporary file
	tempFile, err := os.Create(tempPath)
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer func() {
		tempFile.Close()
		if err != nil {
			os.Remove(tempPath) // Clean up on error
		}
	}()

	// Create progress indicator
	logrus.Infof("Downloading %s (%d bytes)...", update.ServerFile.Name, resp.ContentLength)

	// Create a hash writer if we need to verify the download
	hasher := sha256.New()
	var writer io.Writer = tempFile

	if update.ServerFile.Hash != "" {
		writer = io.MultiWriter(tempFile, hasher)
	}

	// Copy with simple progress logging
	written, err := io.Copy(writer, resp.Body)
	if err != nil {
		return fmt.Errorf("failed to download file: %w", err)
	}

	logrus.Infof("Downloaded %d bytes successfully", written)

	// Verify hash if provided
	if update.ServerFile.Hash != "" {
		computedHash := fmt.Sprintf("%x", hasher.Sum(nil))
		if computedHash != update.ServerFile.Hash {
			return fmt.Errorf("hash verification failed: expected %s, got %s", 
				update.ServerFile.Hash, computedHash)
		}
		logrus.Debug("Hash verification successful")
	}

	// Close the temporary file before moving it
	tempFile.Close()

	// For existing files, create backup
	if !update.IsNew {
		backupPath := targetPath + ".backup"
		if err := u.createBackup(targetPath, backupPath); err != nil {
			logrus.Warnf("Failed to create backup for %s: %v", targetPath, err)
		} else {
			logrus.Debugf("Created backup: %s", backupPath)
		}
	}

	// Move temporary file to final location
	if err := os.Rename(tempPath, targetPath); err != nil {
		return fmt.Errorf("failed to move downloaded file: %w", err)
	}

	// Set file permissions (executable for .exe files)
	if update.FileType == "exe" {
		if err := os.Chmod(targetPath, 0755); err != nil {
			logrus.Warnf("Failed to set executable permissions on %s: %v", targetPath, err)
		}
	}

	logrus.Infof("Successfully downloaded %s", update.ServerFile.Name)
	return nil
}

// createBackup creates a backup of an existing file
func (u *Updater) createBackup(sourcePath, backupPath string) error {
	sourceFile, err := os.Open(sourcePath)
	if err != nil {
		return err
	}
	defer sourceFile.Close()

	backupFile, err := os.Create(backupPath)
	if err != nil {
		return err
	}
	defer backupFile.Close()

	_, err = io.Copy(backupFile, sourceFile)
	return err
}

// verifyDownload verifies that a downloaded file matches expected criteria
func (u *Updater) verifyDownload(filePath string, expectedSize int64, expectedHash string) error {
	// Check file size
	info, err := os.Stat(filePath)
	if err != nil {
		return fmt.Errorf("failed to stat downloaded file: %w", err)
	}

	if expectedSize > 0 && info.Size() != expectedSize {
		return fmt.Errorf("size mismatch: expected %d, got %d", expectedSize, info.Size())
	}

	// Check hash if provided
	if expectedHash != "" {
		file, err := os.Open(filePath)
		if err != nil {
			return fmt.Errorf("failed to open file for hash verification: %w", err)
		}
		defer file.Close()

		hasher := sha256.New()
		if _, err := io.Copy(hasher, file); err != nil {
			return fmt.Errorf("failed to compute hash: %w", err)
		}

		computedHash := fmt.Sprintf("%x", hasher.Sum(nil))
		if computedHash != expectedHash {
			return fmt.Errorf("hash mismatch: expected %s, got %s", expectedHash, computedHash)
		}
	}

	return nil
}