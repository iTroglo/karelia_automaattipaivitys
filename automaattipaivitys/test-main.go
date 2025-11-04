package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// Minimal config structure for testing
type TestConfig struct {
	EnableBeta bool     `json:"enable_beta"`
	Servers    []Server `json:"servers"`
}

type Server struct {
	Name    string  `json:"name"`
	BaseURL string  `json:"base_url"`
	Folders Folders `json:"folders"`
}

type Folders struct {
	EXEFolder string `json:"exe_folder"`
	XMLFolder string `json:"xml_folder"`
}

func main() {
	fmt.Println("Automaattipaivitys - Configuration Test")
	
	// Test configuration loading
	data, err := os.ReadFile("config.json")
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
		return
	}
	
	var config TestConfig
	if err := json.Unmarshal(data, &config); err != nil {
		fmt.Printf("Error parsing config: %v\n", err)
		return
	}
	
	fmt.Printf("✓ Configuration loaded successfully\n")
	fmt.Printf("✓ Beta enabled: %v\n", config.EnableBeta)
	fmt.Printf("✓ Number of servers: %d\n", len(config.Servers))
	
	for i, server := range config.Servers {
		fmt.Printf("  Server %d: %s (%s)\n", i+1, server.Name, server.BaseURL)
		fmt.Printf("    EXE folder: %s\n", server.Folders.EXEFolder)
		fmt.Printf("    XML folder: %s\n", server.Folders.XMLFolder)
	}
	
	fmt.Println("\n✓ Basic functionality verified!")
	fmt.Println("\nNote: This is a simplified test version.")
	fmt.Println("The full application includes:")
	fmt.Println("- Multi-server update checking")
	fmt.Println("- File version comparison")
	fmt.Println("- Secure file downloading with retry logic")
	fmt.Println("- Backup creation before updates")
	fmt.Println("- Beta version support")
	fmt.Println("- Hash verification")
	fmt.Println("- Comprehensive logging")
}