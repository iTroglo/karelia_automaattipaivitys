# Quick Start Guide - Automaattipaivitys

## Overview
This auto-updater system helps you automatically update VB6 applications by checking servers for newer versions of EXE and XML files.

## Files You Have
- `automaattipaivitys.exe` - The main application (Windows)
- `config.json.example` - Example configuration file
- `README.md` - Full documentation
- `server-example/` - Test server for development

## Quick Setup

### 1. Create Configuration File
Copy `config.json.example` to `config.json` and customize for your servers:

```json
{
  "enable_beta": false,
  "timeout": 30,
  "retry_attempts": 3,
  "file_types": {
    "include_exe": true,
    "include_xml": true
  },
  "servers": [
    {
      "name": "Your Update Server",
      "base_url": "https://your-server.com",
      "username": "",
      "password": "",
      "folders": {
        "exe_folder": "releases/exe",
        "xml_folder": "releases/xml",
        "beta_exe_folder": "beta/exe",
        "beta_xml_folder": "beta/xml"
      }
    }
  ]
}
```

### 2. Set Up Your Update Server
Your server needs to provide manifest files at these URLs:
- `https://your-server.com/releases/exe/manifest.json`
- `https://your-server.com/releases/xml/manifest.json`

Example manifest format:
```json
{
  "server_name": "Production Server",
  "timestamp": "2023-11-04T15:30:00Z",
  "files": [
    {
      "name": "MyApp.exe",
      "version": "1.2.3",
      "size": 2048576,
      "hash": "sha256-hash-here",
      "url": "https://your-server.com/releases/exe/MyApp.exe"
    }
  ]
}
```

### 3. Basic Usage

**Test what would be updated (dry run):**
```cmd
automaattipaivitys.exe -dry-run -verbose
```

**Update files in current directory:**
```cmd
automaattipaivitys.exe
```

**Update files in specific directory:**
```cmd
automaattipaivitys.exe -path "C:\MyVB6Apps"
```

**Use custom config file:**
```cmd
automaattipaivitys.exe -config "my-config.json"
```

### 4. Testing with Local Server

For testing, you can use the included Python test server:

1. Put test files in `server-example/releases/exe/` and `server-example/releases/xml/`
2. Run: `python3 server-example/test-server.py`
3. Configure your `config.json` to use `http://localhost:8000`
4. Test the updater

### 5. Automation

For production use, schedule the updater to run automatically:

**Windows Task Scheduler:**
- Program: `C:\Path\To\automaattipaivitys.exe`
- Arguments: `-path "C:\MyVB6Apps"`
- Schedule: Daily or as needed

**Batch Script Example:**
```batch
@echo off
cd /d "C:\Path\To\Updater"
automaattipaivitys.exe -path "C:\MyVB6Apps" >> update.log 2>&1
```

## Important Notes

- **Backups**: The updater automatically creates `.backup` files before replacing
- **Verification**: Downloaded files are verified using SHA256 checksums
- **Logging**: Use `-verbose` flag for detailed operation logs
- **Safety**: Always test with `-dry-run` first
- **Beta Versions**: Set `"enable_beta": true` to download beta versions

## Troubleshooting

**Connection Issues:**
- Check server URLs in config.json
- Verify network connectivity
- Check authentication credentials

**No Updates Found:**
- Ensure manifest.json files exist on server
- Check file naming matches between local and server
- Verify version comparison logic

**Download Failures:**
- Check disk space
- Verify file permissions
- Check server file availability

For more details, see the full README.md file.