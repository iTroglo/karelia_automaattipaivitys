# Updating Running Programs - Comprehensive Guide

## The Challenge

Updating a program that's currently running presents several technical challenges:

### **Windows File Locking**
- Windows locks executable files when they're running
- Attempting to overwrite a running .exe file results in "Access Denied"
- The OS prevents modification to protect against corruption

### **Process Handles**
- Running programs hold file handles to their own executable
- These handles prevent file replacement operations
- Memory-mapped files compound the issue

## Solutions Implemented

### **1. Direct Replace Strategy (`replace`)**
**What it does:** Attempts direct file replacement
**Best for:** Non-running applications
**Limitations:** Fails if target process is running

```json
{
  "update_strategy": "replace"
}
```

### **2. Stop and Replace Strategy (`stop_replace`)**
**What it does:** 
- Detects running processes
- Gracefully terminates them (SIGTERM on Unix, close on Windows)
- Replaces the executable
- Logs completion (manual restart required)

**Best for:** Applications that can be safely stopped and manually restarted

```json
{
  "update_strategy": "stop_replace"
}
```

**Process:**
1. Find all PIDs running the target executable
2. Send termination signal
3. Wait up to 30 seconds for graceful shutdown
4. Force kill if necessary
5. Replace file
6. Log success (user must restart)

### **3. Staged Update Strategy (`staged`) - RECOMMENDED**
**What it does:**
- Downloads updates to a staging directory
- Creates a batch script for applying updates
- User applies update when convenient

**Best for:** Production environments where uptime is critical

```json
{
  "update_strategy": "staged"
}
```

**Process:**
1. Create `.update_staging` directory
2. Download new files to staging area
3. Create `apply_update.bat` script
4. User runs script when ready

**Generated Script:**
```batch
@echo off
echo Stopping application...
taskkill /F /IM "myapp.exe" 2>nul
timeout /t 2 /nobreak >nul
echo Backing up current file...
move "myapp.exe" "myapp.exe.backup"
echo Installing new version...
move ".update_staging\myapp.exe" "myapp.exe"
echo Update completed!
pause
```

### **4. Rename Strategy (`rename`)**
**What it does:**
- Renames current executable to `.old`
- Places new executable in original location
- Process continues running old version until restart

**Best for:** Applications that check for updates on startup

```json
{
  "update_strategy": "rename"
}
```

**Advantages:**
- Non-disruptive to running process
- New version ready for next startup
- Automatic rollback if download fails

### **5. Service Strategy (`service`)**
**What it does:**
- Stops Windows service
- Replaces executable
- Restarts service

**Best for:** Windows services
**Status:** Framework ready, needs Windows API implementation

```json
{
  "update_strategy": "service"
}
```

## Configuration Examples

### **Basic Configuration**
```json
{
  "enable_beta": false,
  "timeout": 30,
  "retry_attempts": 3,
  "update_strategy": "staged",
  "file_types": {
    "include_exe": true,
    "include_xml": true
  },
  "servers": [
    {
      "name": "Production Server",
      "base_url": "https://updates.example.com",
      "folders": {
        "exe_folder": "releases/exe",
        "xml_folder": "releases/xml"
      }
    }
  ]
}
```

### **Aggressive Update Configuration**
```json
{
  "update_strategy": "stop_replace",
  "timeout": 60,
  "retry_attempts": 5
}
```

### **Safe Production Configuration**
```json
{
  "update_strategy": "staged",
  "timeout": 30,
  "retry_attempts": 3
}
```

## Process Detection

The system automatically detects running processes using:

### **Windows:**
- `tasklist` command to enumerate processes
- Process name matching against target executable
- PID extraction for process management

### **Unix/Linux:**
- `pgrep` command for process discovery
- Signal-based process management
- SIGTERM for graceful shutdown, SIGKILL for force

## Best Practices

### **For Development:**
1. Use `stop_replace` strategy
2. Ensure applications handle SIGTERM gracefully
3. Implement proper shutdown procedures

### **For Production:**
1. Use `staged` strategy
2. Schedule updates during maintenance windows
3. Test update procedures in staging environment
4. Monitor update success/failure

### **For Services:**
1. Implement service control
2. Use `service` strategy when available
3. Ensure proper service dependencies

### **For High-Availability Systems:**
1. Use `rename` strategy
2. Implement update detection on startup
3. Plan for rolling updates across instances

## Error Handling

### **Common Issues:**
- **Permission Denied:** Process is running, use different strategy
- **Access Denied:** Insufficient privileges, run as administrator
- **File Not Found:** Process already stopped, path changed
- **Timeout:** Process not responding to shutdown signals

### **Recovery:**
- Automatic rollback on download failure
- Backup creation before replacement
- Detailed logging for troubleshooting
- Manual recovery procedures documented

## Security Considerations

### **Process Termination:**
- Only terminate processes matching exact executable name
- Require appropriate privileges for process control
- Log all termination attempts

### **File Operations:**
- Verify checksums before replacement
- Create backups before modification
- Use atomic operations where possible
- Validate file permissions

### **Staging:**
- Secure staging directory permissions
- Validate staged files before application
- Clean up staging area after updates

This comprehensive approach ensures reliable updates while minimizing disruption to running systems.