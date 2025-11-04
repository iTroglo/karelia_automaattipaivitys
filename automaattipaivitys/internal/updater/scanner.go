package updater

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/sirupsen/logrus"
)

// scanLocalFiles scans the local directory for EXE and XML files
func (u *Updater) scanLocalFiles(localPath string) (map[string]*LocalFileInfo, error) {
	files := make(map[string]*LocalFileInfo)

	err := filepath.Walk(localPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			logrus.Warnf("Error accessing path %s: %v", path, err)
			return nil // Continue walking
		}

		if info.IsDir() {
			return nil
		}

		ext := getFileExtension(info.Name())
		
		// Check if this file type should be processed
		shouldProcess := false
		if ext == "exe" && u.config.FileTypes.IncludeEXE {
			shouldProcess = true
		} else if ext == "xml" && u.config.FileTypes.IncludeXML {
			shouldProcess = true
		}

		if !shouldProcess {
			return nil
		}

		localFile := &LocalFileInfo{
			Name:    info.Name(),
			Path:    path,
			Size:    info.Size(),
			ModTime: info.ModTime(),
		}

		// Extract version information
		if ext == "exe" {
			if version, err := u.getEXEVersion(path); err == nil {
				localFile.Version = version
			} else {
				logrus.Debugf("Could not extract version from %s: %v", path, err)
			}
		} else if ext == "xml" {
			// For XML files, we might use file modification time or content hash
			// as a version indicator, or parse version from XML content
			localFile.Version = info.ModTime().Format("2006-01-02T15:04:05")
		}

		// Use lowercase filename as key for case-insensitive comparison
		key := strings.ToLower(info.Name())
		files[key] = localFile

		logrus.Debugf("Found local file: %s (version: %s, size: %d)", 
			info.Name(), localFile.Version, localFile.Size)

		return nil
	})

	if err != nil {
		return nil, err
	}

	return files, nil
}

// getEXEVersion extracts version information from a Windows PE file
func (u *Updater) getEXEVersion(filePath string) (string, error) {
	// On non-Windows systems, we'll use a simpler approach
	if runtime.GOOS != "windows" {
		return u.getSimpleEXEVersion(filePath)
	}
	
	// On Windows, we could use the debug/pe package or Windows APIs
	// For now, fall back to simple version
	return u.getSimpleEXEVersion(filePath)
}

// extractVersionFromPE extracts version information from PE resources
// This is a placeholder for Windows-specific implementation
func (u *Updater) extractVersionFromPE(filePath string) (string, error) {
	return "", fmt.Errorf("PE version extraction not implemented for this platform")
}

// Alternative simple version extraction for EXE files
// This is a fallback method that looks for version patterns in the file
func (u *Updater) getSimpleEXEVersion(filePath string) (string, error) {
	// Read file stats as a simple version indicator
	info, err := os.Stat(filePath)
	if err != nil {
		return "", err
	}
	
	// Use modification time as version for now
	// In a real scenario, you might want to:
	// 1. Parse the actual version resource from the PE file
	// 2. Use file hash as version
	// 3. Use custom version embedded in the file
	
	return info.ModTime().Format("2006-01-02T15:04:05"), nil
}

// FileVersionInfo represents version information extracted from a file
type FileVersionInfo struct {
	FileVersion    string
	ProductVersion string
	CompanyName    string
	ProductName    string
	FileDescription string
}