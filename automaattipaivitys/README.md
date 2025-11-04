# Automaattipaivitys

An automatic update system for VB6 software that monitors servers for newer versions of EXE and XML files and downloads them when available.

## Features

- **Multi-server support**: Check multiple servers for updates
- **File type filtering**: Monitor .exe and/or .xml files
- **Beta version support**: Option to download beta versions from separate folders
- **Version comparison**: Smart version detection and comparison
- **Progress tracking**: Visual progress bars during downloads
- **Backup creation**: Automatic backup of replaced files
- **Retry logic**: Configurable retry attempts for failed downloads
- **Dry-run mode**: Preview what would be updated without downloading
- **Authentication support**: HTTP Basic Auth for protected servers
- **Hash verification**: Verify downloaded files using SHA256 checksums

## Installation

### From Source

1. Make sure you have Go 1.21 or later installed
2. Clone or download this repository
3. Build the application:

```bash
go build -o automaattipaivitys main.go
```

### Binary Release

Download the latest binary from the releases page.

## Configuration

Create a `config.json` file based on the provided `config.json.example`:

```json
{
  "enable_beta": false,
  "update_url": "https://your-update-server.com",
  "timeout": 30,
  "retry_attempts": 3,
  "file_types": {
    "include_exe": true,
    "include_xml": true
  },
  "servers": [
    {
      "name": "Main Production Server",
      "base_url": "https://updates.example.com",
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

### Configuration Options

- **enable_beta**: Set to `true` to download beta versions from beta folders
- **timeout**: HTTP request timeout in seconds
- **retry_attempts**: Number of retry attempts for failed downloads
- **file_types**: Specify which file types to monitor
- **servers**: Array of server configurations

#### Server Configuration

- **name**: Friendly name for the server (for logging)
- **base_url**: Base URL of the update server
- **username/password**: Optional HTTP Basic Auth credentials
- **folders**: Folder paths for different file types and versions

## Server Setup

Your update servers need to provide manifest files that list available updates. The updater expects manifest files at:

- `{base_url}/{folder}/manifest.json`

### Manifest Format

```json
{
  "server_name": "Production Server",
  "timestamp": "2023-11-04T10:30:00Z",
  "files": [
    {
      "name": "myapp.exe",
      "version": "1.2.3",
      "size": 1048576,
      "hash": "sha256-hash-of-file",
      "url": "https://updates.example.com/releases/exe/myapp.exe"
    },
    {
      "name": "config.xml",
      "version": "2023-11-04T10:30:00",
      "size": 2048,
      "hash": "sha256-hash-of-file",
      "url": "https://updates.example.com/releases/xml/config.xml"
    }
  ]
}
```

### Server Directory Structure

```
update-server/
├── releases/
│   ├── exe/
│   │   ├── manifest.json
│   │   ├── myapp.exe
│   │   └── another-app.exe
│   └── xml/
│       ├── manifest.json
│       ├── config.xml
│       └── settings.xml
└── beta/
    ├── exe/
    │   ├── manifest.json
    │   └── myapp.exe
    └── xml/
        ├── manifest.json
        └── config.xml
```

## Usage

### Basic Usage

```bash
# Update files in current directory using config.json
./automaattipaivitys

# Update files in specific directory
./automaattipaivitys -path /path/to/software

# Use custom config file
./automaattipaivitys -config /path/to/custom-config.json

# Dry run (show what would be updated)
./automaattipaivitys -dry-run

# Verbose logging
./automaattipaivitys -verbose

# Show version
./automaattipaivitys -version
```

### Command Line Options

- `-config`: Path to configuration file (default: "config.json")
- `-path`: Local path to scan for files (default: current directory)
- `-verbose`: Enable verbose logging
- `-dry-run`: Show what would be updated without downloading
- `-version`: Show version information

## Version Detection

### EXE Files

For .exe files, the updater attempts to extract version information from the PE file header. If version extraction fails, it falls back to using the file's modification timestamp.

### XML Files

For .xml files, the updater uses the file's modification timestamp as the version identifier. You can also embed version information in the XML content for more precise version control.

## Error Handling

The updater includes comprehensive error handling:

- **Network errors**: Automatic retry with exponential backoff
- **Authentication errors**: Clear error messages for auth failures
- **File corruption**: Hash verification for downloaded files
- **Disk space**: Checks available space before downloading
- **Backup failures**: Warns but continues with updates

## Logging

The updater provides detailed logging:

- **INFO**: Standard operation information
- **DEBUG**: Detailed debugging information (use `-verbose`)
- **WARN**: Non-fatal warnings
- **ERROR**: Error conditions

## Security Considerations

- Use HTTPS for all server communications
- Store passwords securely (consider environment variables)
- Verify file hashes to prevent corruption/tampering
- Regular backup of critical files
- Restrict file permissions appropriately

## Building from Source

```bash
# Clone the repository
git clone <repository-url>
cd automaattipaivitys

# Download dependencies
go mod download

# Build for current platform
go build -o automaattipaivitys main.go

# Build for Windows (if on different platform)
GOOS=windows GOARCH=amd64 go build -o automaattipaivitys.exe main.go

# Build with version information
go build -ldflags "-X main.Version=1.0.0" -o automaattipaivitys main.go
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

[Specify your license here]

## Support

For support, please [specify support contact information].