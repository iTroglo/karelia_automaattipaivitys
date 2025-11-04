package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Config represents the main configuration structure
type Config struct {
	// Global settings
	EnableBeta    bool   `json:"enable_beta"`
	UpdateURL     string `json:"update_url"`
	Timeout       int    `json:"timeout"`       // in seconds
	RetryAttempts int    `json:"retry_attempts"`
	
	// Update strategy for running processes
	UpdateStrategy string `json:"update_strategy"` // "replace", "stop_replace", "staged", "rename", "service"
	
	// File type settings
	FileTypes FileTypesConfig `json:"file_types"`
	
	// Server configurations
	Servers []ServerConfig `json:"servers"`
}

// FileTypesConfig specifies which file types to monitor
type FileTypesConfig struct {
	IncludeEXE bool `json:"include_exe"`
	IncludeXML bool `json:"include_xml"`
}

// ServerConfig represents a server configuration
type ServerConfig struct {
	Name     string `json:"name"`
	BaseURL  string `json:"base_url"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	
	// Folder configurations for different file types
	Folders FolderConfig `json:"folders"`
}

// FolderConfig specifies folder paths for different file types and versions
type FolderConfig struct {
	// Production folders
	EXEFolder string `json:"exe_folder"`
	XMLFolder string `json:"xml_folder"`
	
	// Beta folders (optional, used when enable_beta is true)
	BetaEXEFolder string `json:"beta_exe_folder,omitempty"`
	BetaXMLFolder string `json:"beta_xml_folder,omitempty"`
}

// FileInfo represents information about a file
type FileInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Size    int64  `json:"size"`
	Hash    string `json:"hash,omitempty"`
	URL     string `json:"url"`
}

// ServerManifest represents the manifest returned by the server
type ServerManifest struct {
	ServerName string     `json:"server_name"`
	Timestamp  string     `json:"timestamp"`
	Files      []FileInfo `json:"files"`
}

// Load reads and parses the configuration file
func Load(configPath string) (*Config, error) {
	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var config Config
	if err := json.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("invalid configuration: %w", err)
	}

	return &config, nil
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if len(c.Servers) == 0 {
		return fmt.Errorf("at least one server must be configured")
	}

	if !c.FileTypes.IncludeEXE && !c.FileTypes.IncludeXML {
		return fmt.Errorf("at least one file type (exe or xml) must be enabled")
	}

	if c.Timeout <= 0 {
		c.Timeout = 30 // default timeout
	}

	if c.RetryAttempts <= 0 {
		c.RetryAttempts = 3 // default retry attempts
	}

	// Set default update strategy
	if c.UpdateStrategy == "" {
		c.UpdateStrategy = "staged" // safest default
	}

	for i, server := range c.Servers {
		if err := server.Validate(); err != nil {
			return fmt.Errorf("server %d validation failed: %w", i, err)
		}
	}

	return nil
}

// Validate checks if the server configuration is valid
func (s *ServerConfig) Validate() error {
	if s.Name == "" {
		return fmt.Errorf("server name cannot be empty")
	}

	if s.BaseURL == "" {
		return fmt.Errorf("server base URL cannot be empty")
	}

	if !strings.HasPrefix(s.BaseURL, "http://") && !strings.HasPrefix(s.BaseURL, "https://") {
		return fmt.Errorf("server base URL must start with http:// or https://")
	}

	return nil
}

// GetFolderForFileType returns the appropriate folder for the given file type
func (s *ServerConfig) GetFolderForFileType(fileType string, enableBeta bool) string {
	switch strings.ToLower(fileType) {
	case "exe":
		if enableBeta && s.Folders.BetaEXEFolder != "" {
			return s.Folders.BetaEXEFolder
		}
		return s.Folders.EXEFolder
	case "xml":
		if enableBeta && s.Folders.BetaXMLFolder != "" {
			return s.Folders.BetaXMLFolder
		}
		return s.Folders.XMLFolder
	default:
		return ""
	}
}

// GetManifestURL returns the URL for getting the file manifest from this server
func (s *ServerConfig) GetManifestURL(fileType string, enableBeta bool) string {
	folder := s.GetFolderForFileType(fileType, enableBeta)
	if folder == "" {
		return ""
	}
	
	baseURL := strings.TrimRight(s.BaseURL, "/")
	folder = strings.Trim(folder, "/")
	
	return fmt.Sprintf("%s/%s/manifest.json", baseURL, folder)
}

// GetFileURL returns the download URL for a specific file
func (s *ServerConfig) GetFileURL(filename, fileType string, enableBeta bool) string {
	folder := s.GetFolderForFileType(fileType, enableBeta)
	if folder == "" {
		return ""
	}
	
	baseURL := strings.TrimRight(s.BaseURL, "/")
	folder = strings.Trim(folder, "/")
	
	return fmt.Sprintf("%s/%s/%s", baseURL, folder, filename)
}