package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"automaattipaivitys/internal/config"
	"automaattipaivitys/internal/updater"

	"github.com/sirupsen/logrus"
)

var (
	configPath  = flag.String("config", "config.json", "Path to configuration file")
	localPath   = flag.String("path", ".", "Local path to scan for files")
	verbose     = flag.Bool("verbose", false, "Enable verbose logging")
	dryRun      = flag.Bool("dry-run", false, "Show what would be updated without downloading")
	showVersion = flag.Bool("version", false, "Show version information")
)

const Version = "1.0.0"

func main() {
	flag.Parse()

	if *showVersion {
		fmt.Printf("Automaattipäivitys v%s\n", Version)
		os.Exit(0)
	}

	// Setup logging
	if *verbose {
		logrus.SetLevel(logrus.DebugLevel)
	} else {
		logrus.SetLevel(logrus.InfoLevel)
	}

	logrus.SetFormatter(&logrus.TextFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
		FullTimestamp:   true,
	})

	logrus.Infof("Automaattipäivitys v%s starting", Version)

	// Load configuration
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Validate local path
	absPath, err := filepath.Abs(*localPath)
	if err != nil {
		log.Fatalf("Invalid local path: %v", err)
	}

	if _, err := os.Stat(absPath); os.IsNotExist(err) {
		log.Fatalf("Local path does not exist: %s", absPath)
	}

	logrus.Infof("Scanning local path: %s", absPath)

	// Create updater instance
	upd := updater.New(cfg, *dryRun)

	// Run the update process
	if err := upd.Run(absPath); err != nil {
		log.Fatalf("Update process failed: %v", err)
	}

	logrus.Info("Update process completed successfully")
}