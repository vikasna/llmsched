# LLM Scheduler - Windows Startup Guide

This guide provides instructions for setting up and running the LLM Scheduler Node Agent on Windows to serve as an execution node. **Note**: The control plane (API Gateway, Job Queue, Resource Manager, etc.) must run on Linux. Only the Node Agent supports Windows.

## Table of Contents
1. [System Requirements](#system-requirements)
2. [Prerequisites](#prerequisites)
3. [Building the Node Agent](#building-the-node-agent)
4. [Configuration](#configuration)
5. [Starting the Node Agent](#starting-the-node-agent)
6. [Testing](#testing)
7. [Running as a Windows Service](#running-as-a-windows-service)
8. [Troubleshooting](#troubleshooting)

## System Requirements

### Hardware
- **CPU**: 2+ cores
- **RAM**: 4GB minimum
- **Disk**: 5GB+ free space
- **Network**: Connectivity to Linux control plane

### Software
- **OS**: Windows 10/11 or Windows Server 2019/2022
- **Go**: Version 1.21 or higher
- **Docker Desktop**: For container-based job execution (optional but recommended)
- **Git**: For cloning the repository

## Prerequisites

### 1. Install Go

1. Download Go installer from https://go.dev/dl/
   - Get the Windows MSI installer (e.g., `go1.21.5.windows-amd64.msi`)

2. Run the installer
   - Use default installation path: `C:\Program Files\Go`

3. Verify installation:
   ```powershell
   go version
   # Should output: go version go1.21.5 windows/amd64
   ```

### 2. Install Git

1. Download Git for Windows from https://git-scm.com/download/win

2. Run the installer with default options

3. Verify installation:
   ```powershell
   git --version
   ```

### 3. Install Docker Desktop (Optional)

If you want to execute containerized jobs:

1. Download Docker Desktop from https://www.docker.com/products/docker-desktop/

2. Install and start Docker Desktop

3. Verify installation:
   ```powershell
   docker --version
   ```

### 4. Install Protocol Buffers Compiler

1. Download protoc from https://github.com/protocolbuffers/protobuf/releases
   - Get `protoc-25.1-win64.zip`

2. Extract to `C:\protoc`

3. Add to PATH:
   ```powershell
   # Open PowerShell as Administrator
   $env:Path += ";C:\protoc\bin"
   [Environment]::SetEnvironmentVariable("Path", $env:Path, [EnvironmentVariableTarget]::Machine)
   ```

4. Verify installation:
   ```powershell
   protoc --version
   # Should output: libprotoc 25.1
   ```

### 5. Install Go Protocol Buffer Plugins

```powershell
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Add Go bin to PATH
$env:Path += ";$env:USERPROFILE\go\bin"
[Environment]::SetEnvironmentVariable("Path", $env:Path, [EnvironmentVariableTarget]::User)
```

## Building the Node Agent

### 1. Clone the Repository

```powershell
# Using PowerShell
cd C:\
git clone <repository-url>
cd llmsched
```

### 2. Generate Protocol Buffer Code

```powershell
# Create a Windows version of the proto generation script
$protocPath = "C:\protoc\bin\protoc.exe"

# Generate Go code
& $protocPath `
    --go_out=pkg/pb `
    --go_opt=module=github.com/yourusername/llmsched/pkg/pb `
    --go-grpc_out=pkg/pb `
    --go-grpc_opt=module=github.com/yourusername/llmsched/pkg/pb `
    api/v1/*.proto
```

**Or** create a batch file `build-proto.bat`:

```batch
@echo off
protoc --go_out=pkg/pb ^
       --go_opt=module=github.com/yourusername/llmsched/pkg/pb ^
       --go-grpc_out=pkg/pb ^
       --go-grpc_opt=module=github.com/yourusername/llmsched/pkg/pb ^
       api/v1/*.proto
```

### 3. Build the Node Agent

```powershell
# Build for Windows
go build -o bin\node-agent.exe cmd\node-agent\main.go

# Verify the binary was created
dir bin\node-agent.exe
```

## Configuration

### 1. Create Windows Configuration

Create or edit `configs\agent-windows.yaml`:

```yaml
server:
  name: "node-agent-windows"
  environment: "production"

grpc:
  # Point to your Linux control plane Resource Manager
  listen: "YOUR_LINUX_SERVER_IP:9092"

database:
  # Point to your Linux control plane PostgreSQL
  host: "YOUR_LINUX_SERVER_IP"
  port: 5432
  user: "llmsched"
  password: "llmsched123"
  database: "llmsched"
  sslmode: "disable"

message_bus:
  urls:
    # Point to your Linux control plane NATS server
    - "nats://YOUR_LINUX_SERVER_IP:4222"

logging:
  level: "info"
  format: "json"
```

**Important**: Replace `YOUR_LINUX_SERVER_IP` with the actual IP address of your Linux control plane server.

### 2. Configure Windows Firewall

Allow outbound connections to the Linux control plane:

```powershell
# Open PowerShell as Administrator

# Allow outbound to Resource Manager (port 9092)
New-NetFirewallRule -DisplayName "LLM Scheduler - Resource Manager" `
    -Direction Outbound -LocalPort Any -Protocol TCP `
    -RemotePort 9092 -Action Allow

# Allow outbound to NATS (port 4222)
New-NetFirewallRule -DisplayName "LLM Scheduler - NATS" `
    -Direction Outbound -LocalPort Any -Protocol TCP `
    -RemotePort 4222 -Action Allow

# Allow outbound to PostgreSQL (port 5432)
New-NetFirewallRule -DisplayName "LLM Scheduler - PostgreSQL" `
    -Direction Outbound -LocalPort Any -Protocol TCP `
    -RemotePort 5432 -Action Allow
```

## Starting the Node Agent

### Method 1: PowerShell (Development/Testing)

```powershell
# Start the node agent
.\bin\node-agent.exe -config configs\agent-windows.yaml

# You should see output like:
# {"level":"info","msg":"Node registered","node_id":"..."}
# {"level":"info","msg":"Node agent started","node_id":"..."}
```

### Method 2: Background Process

```powershell
# Start in background
Start-Process -FilePath ".\bin\node-agent.exe" `
    -ArgumentList "-config", "configs\agent-windows.yaml" `
    -WindowStyle Hidden `
    -RedirectStandardOutput "logs\node-agent.log" `
    -RedirectStandardError "logs\node-agent-error.log"
```

### Method 3: Task Scheduler (Persistent)

1. Open Task Scheduler (`taskschd.msc`)

2. Create a new task:
   - **General** tab:
     - Name: `LLM Scheduler Node Agent`
     - Run whether user is logged on or not
     - Run with highest privileges

   - **Triggers** tab:
     - New trigger: At startup

   - **Actions** tab:
     - Action: Start a program
     - Program: `C:\llmsched\bin\node-agent.exe`
     - Arguments: `-config C:\llmsched\configs\agent-windows.yaml`
     - Start in: `C:\llmsched`

   - **Settings** tab:
     - Allow task to be run on demand
     - If task fails, restart every 1 minute
     - Stop task if runs longer than: Disabled

3. Save and start the task

## Testing

### 1. Verify Node Registration

On your Linux control plane, check if the Windows node registered:

```bash
# From Linux server
curl http://localhost:8080/api/v1/nodes

# Should show the Windows node in the list
```

### 2. Check Node Agent Logs

```powershell
# View logs
Get-Content logs\node-agent.log -Tail 50

# Watch logs in real-time
Get-Content logs\node-agent.log -Wait
```

### 3. Submit a Test Job

From the Linux control plane:

```bash
curl -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "windows-test-job",
    "user_id": "test-user",
    "priority": "normal",
    "queue": "windows",
    "script": "echo Hello from Windows",
    "resources": {
      "cpu_cores": 1,
      "memory_gb": 2.0,
      "gpu_count": 0,
      "gpu_memory_gb": 0.0,
      "disk_gb": 5.0
    }
  }'
```

### 4. Monitor Job Execution

```powershell
# Check node agent logs for job execution
Get-Content logs\node-agent.log -Wait
```

## Running as a Windows Service

For production deployments, you can run the Node Agent as a Windows Service using NSSM (Non-Sucking Service Manager).

### 1. Install NSSM

```powershell
# Download NSSM
Invoke-WebRequest -Uri "https://nssm.cc/release/nssm-2.24.zip" -OutFile "nssm.zip"

# Extract
Expand-Archive -Path "nssm.zip" -DestinationPath "C:\nssm"

# Add to PATH
$env:Path += ";C:\nssm\nssm-2.24\win64"
[Environment]::SetEnvironmentVariable("Path", $env:Path, [EnvironmentVariableTarget]::Machine)
```

### 2. Install the Service

```powershell
# Open PowerShell as Administrator

# Navigate to project directory
cd C:\llmsched

# Install service
nssm install LLMSchedulerAgent "C:\llmsched\bin\node-agent.exe" `
    "-config C:\llmsched\configs\agent-windows.yaml"

# Set service description
nssm set LLMSchedulerAgent Description "LLM Scheduler Node Agent for job execution"

# Set startup directory
nssm set LLMSchedulerAgent AppDirectory "C:\llmsched"

# Set log files
nssm set LLMSchedulerAgent AppStdout "C:\llmsched\logs\node-agent.log"
nssm set LLMSchedulerAgent AppStderr "C:\llmsched\logs\node-agent-error.log"

# Configure restart on failure
nssm set LLMSchedulerAgent AppExit Default Restart
nssm set LLMSchedulerAgent AppRestartDelay 5000
```

### 3. Manage the Service

```powershell
# Start the service
nssm start LLMSchedulerAgent

# Stop the service
nssm stop LLMSchedulerAgent

# Restart the service
nssm restart LLMSchedulerAgent

# Check service status
nssm status LLMSchedulerAgent

# View service configuration
nssm dump LLMSchedulerAgent

# Remove the service (if needed)
nssm remove LLMSchedulerAgent confirm
```

## Troubleshooting

### Connection Refused Errors

**Problem**: Node agent cannot connect to Linux control plane

**Solutions**:

1. **Verify network connectivity**:
   ```powershell
   # Test connection to control plane
   Test-NetConnection -ComputerName YOUR_LINUX_SERVER_IP -Port 9092
   Test-NetConnection -ComputerName YOUR_LINUX_SERVER_IP -Port 4222
   Test-NetConnection -ComputerName YOUR_LINUX_SERVER_IP -Port 5432
   ```

2. **Check Linux firewall**:
   ```bash
   # On Linux server, allow incoming connections
   sudo ufw allow 9092/tcp  # Resource Manager
   sudo ufw allow 4222/tcp  # NATS
   sudo ufw allow 5432/tcp  # PostgreSQL
   ```

3. **Verify PostgreSQL accepts remote connections**:
   ```bash
   # On Linux server, edit postgresql.conf
   sudo nano /etc/postgresql/*/main/postgresql.conf
   # Set: listen_addresses = '*'

   # Edit pg_hba.conf
   sudo nano /etc/postgresql/*/main/pg_hba.conf
   # Add: host    all             all             0.0.0.0/0               md5

   # Restart PostgreSQL
   sudo systemctl restart postgresql
   ```

### Build Errors

**Problem**: Cannot build node agent

**Solutions**:

1. **Ensure Go modules are downloaded**:
   ```powershell
   go mod download
   go mod tidy
   ```

2. **Check Go environment**:
   ```powershell
   go env
   # Verify GOPATH and GOROOT are set correctly
   ```

3. **Clean and rebuild**:
   ```powershell
   Remove-Item -Recurse -Force pkg\pb
   # Regenerate proto files
   # Rebuild binary
   ```

### Permission Errors

**Problem**: Access denied when starting service

**Solutions**:

1. **Run PowerShell as Administrator**

2. **Check file permissions**:
   ```powershell
   # Ensure user has read/write access to llmsched directory
   icacls C:\llmsched /grant Users:F /T
   ```

### Docker Not Available

**Problem**: Jobs fail because Docker is not installed

**Solutions**:

1. **Install Docker Desktop** (see Prerequisites)

2. **Configure Docker to start automatically**:
   - Open Docker Desktop settings
   - Enable "Start Docker Desktop when you log in"

3. **Verify Docker is running**:
   ```powershell
   docker ps
   # Should not show error
   ```

### High CPU Usage

**Problem**: Node agent consumes high CPU

**Solutions**:

1. **Adjust heartbeat interval**: Edit the agent code to reduce heartbeat frequency

2. **Monitor resource collection**: Check if `gopsutil` is causing issues on Windows

3. **Reduce log level**: Set `level: "error"` in config

### Logs Not Working

**Problem**: Log files are not being created

**Solutions**:

1. **Create logs directory**:
   ```powershell
   New-Item -ItemType Directory -Force -Path "C:\llmsched\logs"
   ```

2. **Check permissions**:
   ```powershell
   icacls C:\llmsched\logs
   ```

3. **Verify log file paths in service configuration**

## Performance Optimization

### 1. Resource Monitoring

```powershell
# Monitor CPU and memory usage
Get-Process node-agent | Format-Table Name, CPU, WorkingSet -AutoSize

# Continuous monitoring
while ($true) {
    Get-Process node-agent | Format-Table Name, CPU, WorkingSet -AutoSize
    Start-Sleep -Seconds 5
}
```

### 2. Network Optimization

- Use wired connection instead of Wi-Fi for better reliability
- Ensure low latency to Linux control plane (< 50ms preferred)
- Consider running control plane and nodes in same network/datacenter

### 3. Docker Optimization

- Allocate sufficient resources to Docker Desktop
- Pre-pull commonly used container images
- Use Docker volume mounts for better I/O performance

## Security Considerations

1. **Use Strong Passwords**: Change database password from default

2. **Enable TLS**: Configure encrypted connections to control plane

3. **Firewall Rules**: Only allow outbound to specific control plane IPs

4. **Service Account**: Run Node Agent service with dedicated service account

5. **Keep Updated**: Regularly update Go, Docker, and dependencies

## Multi-Node Setup

To run multiple Windows nodes:

1. Install and configure Node Agent on each Windows machine

2. Each node will auto-register with unique ID

3. Use node labels/pools to organize nodes:
   ```yaml
   # In agent config
   labels:
     datacenter: "west"
     environment: "production"
   pool: "windows-pool"
   ```

4. Target specific nodes when submitting jobs:
   ```json
   {
     "queue": "windows-pool",
     ...
   }
   ```

## Monitoring and Maintenance

### Event Log Integration

Configure logging to Windows Event Log:

```powershell
# Create event source
New-EventLog -LogName Application -Source "LLMSchedulerAgent"

# Log events
Write-EventLog -LogName Application -Source "LLMSchedulerAgent" `
    -EntryType Information -EventId 1 -Message "Node Agent started"
```

### Health Checks

Create a health check script `health-check.ps1`:

```powershell
$process = Get-Process node-agent -ErrorAction SilentlyContinue

if ($process) {
    Write-Host "✓ Node Agent is running (PID: $($process.Id))"
    exit 0
} else {
    Write-Host "✗ Node Agent is not running"
    exit 1
}
```

Run periodically via Task Scheduler.

## Upgrading

To upgrade the Node Agent:

1. **Stop the service**:
   ```powershell
   nssm stop LLMSchedulerAgent
   ```

2. **Pull latest code**:
   ```powershell
   git pull origin main
   ```

3. **Rebuild**:
   ```powershell
   go build -o bin\node-agent.exe cmd\node-agent\main.go
   ```

4. **Start the service**:
   ```powershell
   nssm start LLMSchedulerAgent
   ```

## Next Steps

- Review [LINUX_STARTUP_GUIDE.md](LINUX_STARTUP_GUIDE.md) for control plane setup
- Read [README.md](README.md) for API usage
- Check [consolidated-documentation.md](consolidated-documentation.md) for architecture

## Support

For issues specific to Windows:
- Check Windows Event Viewer
- Review logs in `C:\llmsched\logs\`
- Ensure network connectivity to Linux control plane
- Verify all prerequisites are installed correctly
