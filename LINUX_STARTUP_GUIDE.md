# LLM Scheduler - Linux Startup Guide

This guide provides step-by-step instructions for setting up and running the LLM Scheduler system on Linux (tested on Ubuntu 22.04 and AlmaLinux 8.10).

## Table of Contents
1. [System Requirements](#system-requirements)
2. [Initial Setup](#initial-setup)
3. [Building the System](#building-the-system)
4. [Starting Services](#starting-services)
5. [Testing the System](#testing-the-system)
6. [Monitoring and Logs](#monitoring-and-logs)
7. [Stopping Services](#stopping-services)
8. [Troubleshooting](#troubleshooting)

## System Requirements

### Hardware
- **CPU**: 2+ cores (4+ recommended)
- **RAM**: 4GB minimum (8GB+ recommended for LLM engine)
- **Disk**: 10GB+ free space
- **Network**: Internet connection for initial model download

### Software
- **OS**: Ubuntu 22.04 LTS, AlmaLinux 8.10, or compatible Linux distribution
- **Go**: Version 1.21 or higher
- **Python**: Version 3.11 or higher
- **PostgreSQL**: Version 14 or higher
- **NATS**: Version 2.9 or higher
- **Docker**: Version 29 or higher (for job execution)
- **Protocol Buffers**: Version 4.25 or higher

## Initial Setup

### 1. Clone the Repository

```bash
git clone <repository-url>
cd llmsched
```

### 2. Install Dependencies

#### Option A: Automated Installation (AlmaLinux 8.10)

The repository includes an automated setup script:

```bash
sudo ./scripts/setup-env.sh
```

This script installs:
- Go 1.21.5
- Python 3.11.14
- PostgreSQL 14.20
- NATS Server 2.9.23
- Docker 29.1.3
- Protocol Buffers compiler 4.25.1
- All required development tools

#### Option B: Manual Installation (Ubuntu/Debian)

```bash
# Update package list
sudo apt update

# Install Go
wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz
echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
source ~/.bashrc

# Install Python 3.11
sudo apt install -y python3.11 python3.11-pip python3.11-venv

# Install PostgreSQL
sudo apt install -y postgresql postgresql-contrib

# Install NATS
wget https://github.com/nats-io/nats-server/releases/download/v2.9.23/nats-server-v2.9.23-linux-amd64.tar.gz
tar -xzf nats-server-v2.9.23-linux-amd64.tar.gz
sudo mv nats-server-v2.9.23-linux-amd64/nats-server /usr/local/bin/
sudo chmod +x /usr/local/bin/nats-server

# Install Docker
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh
sudo usermod -aG docker $USER

# Install Protocol Buffers
wget https://github.com/protocolbuffers/protobuf/releases/download/v25.1/protoc-25.1-linux-x86_64.zip
sudo unzip protoc-25.1-linux-x86_64.zip -d /usr/local
sudo chmod +x /usr/local/bin/protoc
```

### 3. Verify Installation

```bash
./scripts/verify-environment.sh
```

This script checks that all required tools are installed and accessible.

### 4. Initialize the Database

#### Start PostgreSQL

```bash
# Ubuntu/Debian
sudo systemctl start postgresql
sudo systemctl enable postgresql

# AlmaLinux/RHEL
sudo systemctl start postgresql
sudo systemctl enable postgresql
```

#### Create Database and User

```bash
# Switch to postgres user
sudo -u postgres psql

# In psql shell, run:
CREATE USER llmsched WITH PASSWORD 'llmsched123';
CREATE DATABASE llmsched OWNER llmsched;
GRANT ALL PRIVILEGES ON DATABASE llmsched TO llmsched;
\q
```

#### Run Database Migrations

```bash
PGPASSWORD=llmsched123 psql -U llmsched -h localhost -d llmsched -f sql/migrations/001_init.sql
```

### 5. Start Infrastructure Services

#### Start NATS

```bash
# Start in background
nats-server &

# Or use systemd (if configured)
sudo systemctl start nats
```

## Building the System

### 1. Generate Protocol Buffer Code

```bash
./scripts/proto-gen.sh
```

This generates Go and Python code from the `.proto` files in `api/v1/`.

### 2. Build Go Services

```bash
./scripts/build.sh
```

This builds all Go services:
- Job Queue Manager
- Resource Manager
- Job Dispatcher
- Node Agent
- API Gateway

Binaries are created in the `bin/` directory.

### 3. Install Python Dependencies

```bash
cd llm-engine
python3.11 -m pip install -r requirements.txt
cd ..
```

### 4. Download the LLM Model

Before starting the services, download the TinyLlama model:

```bash
./scripts/download-model.sh
```

This script will:
- Download TinyLlama-1.1B-Chat-v1.0 model (~638MB)
- Cache it locally in `~/.cache/huggingface/hub/`
- Verify the download completed successfully

**Note**: This is a one-time download. The model files are cached and reused. Internet connectivity is required for the initial download.

## Starting Services

### Automated Startup

Use the provided startup script to launch all services:

```bash
./scripts/start-services.sh
```

This script starts:
1. Job Queue Manager (port 9091)
2. Resource Manager (port 9092)
3. Job Dispatcher (port 9093)
4. Node Agent
5. API Gateway (port 8080)
6. LLM Scheduling Engine

All services run in the background with logs written to `logs/` directory.

### Manual Startup

If you prefer to start services individually:

```bash
# Create logs directory
mkdir -p logs

# Start Job Queue Manager
./bin/job-queue -config configs/jobqueue.yaml > logs/job-queue.log 2>&1 &
echo $! > logs/job-queue.pid

# Start Resource Manager
./bin/resource-manager -config configs/resource-manager.yaml > logs/resource-manager.log 2>&1 &
echo $! > logs/resource-manager.pid

# Start Job Dispatcher
./bin/dispatcher -config configs/dispatcher.yaml > logs/dispatcher.log 2>&1 &
echo $! > logs/dispatcher.pid

# Start Node Agent
./bin/node-agent -config configs/agent.yaml > logs/node-agent.log 2>&1 &
echo $! > logs/node-agent.pid

# Start API Gateway
./bin/gateway -config configs/gateway.yaml > logs/gateway.log 2>&1 &
echo $! > logs/gateway.pid

# Start LLM Engine
cd llm-engine
python3.11 scheduler.py > ../logs/llm-engine.log 2>&1 &
echo $! > ../logs/llm-engine.pid
cd ..
```

## Testing the System

### Automated Testing

```bash
./scripts/test-system.sh
```

This script:
1. Checks API Gateway health
2. Submits a test job
3. Verifies job status
4. Lists all jobs
5. Lists all nodes

### Manual Testing

#### Check Service Health

```bash
# API Gateway health check
curl http://localhost:8080/health

# Expected output:
# {"status":"healthy","time":"2025-12-28T..."}
```

#### Submit a Job

```bash
curl -X POST http://localhost:8080/api/v1/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "name": "my-job",
    "user_id": "user123",
    "priority": "normal",
    "queue": "default",
    "script": "echo Hello World",
    "resources": {
      "cpu_cores": 2,
      "memory_gb": 4.0,
      "gpu_count": 0,
      "gpu_memory_gb": 0.0,
      "disk_gb": 10.0
    }
  }'
```

#### Check Job Status

```bash
# Replace {job_id} with actual job ID from submission
curl http://localhost:8080/api/v1/jobs/{job_id}
```

#### List All Jobs

```bash
curl http://localhost:8080/api/v1/jobs
```

#### List All Nodes

```bash
curl http://localhost:8080/api/v1/nodes
```

## Monitoring and Logs

### View Real-time Logs

```bash
# All services
tail -f logs/*.log

# Specific service
tail -f logs/job-queue.log
tail -f logs/resource-manager.log
tail -f logs/dispatcher.log
tail -f logs/node-agent.log
tail -f logs/gateway.log
tail -f logs/llm-engine.log
```

### Check Service Status

```bash
# Check if all services are running
ps aux | grep -E "(job-queue|resource-manager|dispatcher|node-agent|gateway|scheduler.py)" | grep -v grep
```

### Monitor Resource Usage

```bash
# CPU and memory usage
top

# Specific process monitoring
htop
```

## Stopping Services

### Automated Shutdown

```bash
./scripts/stop-services.sh
```

This gracefully stops all running services.

### Manual Shutdown

```bash
# Kill individual services
kill $(cat logs/job-queue.pid)
kill $(cat logs/resource-manager.pid)
kill $(cat logs/dispatcher.pid)
kill $(cat logs/node-agent.pid)
kill $(cat logs/gateway.pid)
kill $(cat logs/llm-engine.pid)

# Force kill if needed
kill -9 $(cat logs/*.pid)

# Clean up PID files
rm logs/*.pid
```

## Troubleshooting

### Services Won't Start

**Check if required services are running:**

```bash
# Check PostgreSQL
systemctl status postgresql

# Check NATS
pgrep nats-server || echo "NATS not running"

# Start NATS if needed
nats-server &
```

### Database Connection Errors

**Verify database credentials:**

```bash
# Test database connection
PGPASSWORD=llmsched123 psql -U llmsched -h localhost -d llmsched -c "SELECT 1"
```

**Check PostgreSQL is listening:**

```bash
# View PostgreSQL configuration
sudo cat /etc/postgresql/*/main/pg_hba.conf

# Ensure localhost connections are allowed
# Should have a line like:
# host    all             all             127.0.0.1/32            md5
```

### Port Already in Use

If ports are already in use, you can change them in the config files:

- **API Gateway**: Edit `configs/gateway.yaml` (default: 8080)
- **Job Queue**: Edit `configs/jobqueue.yaml` (default: 9091)
- **Resource Manager**: Edit `configs/resource-manager.yaml` (default: 9092)
- **Dispatcher**: Edit `configs/dispatcher.yaml` (default: 9093)

### LLM Engine Slow or Hanging

The LLM engine runs TinyLlama on CPU by default, which can be slow:

**Solution 1: Wait longer** - CPU inference can take 30-60 seconds per job

**Solution 2: Use GPU** (if available):

Edit `configs/llm-engine.yaml`:
```yaml
llm:
  device: "cuda"  # Change from "cpu" to "cuda"
```

### Node Agent Won't Register

**Check logs:**

```bash
tail -20 logs/node-agent.log
```

**Common issues:**
- Resource Manager not running
- Network connectivity issues
- Database constraint violations

### Permission Denied Errors

**Make scripts executable:**

```bash
chmod +x scripts/*.sh
chmod +x llm-engine/scheduler.py
```

### Model Download Fails

**The LLM engine needs internet access to download TinyLlama:**

```bash
# Test internet connectivity
ping huggingface.co

# Manually download the model
python3.11 -c "from transformers import AutoTokenizer, AutoModelForCausalLM; AutoModelForCausalLM.from_pretrained('TinyLlama/TinyLlama-1.1B-Chat-v1.0')"
```

## Configuration Files

All configuration files are in the `configs/` directory:

- `jobqueue.yaml` - Job Queue Manager settings
- `resource-manager.yaml` - Resource Manager settings
- `dispatcher.yaml` - Job Dispatcher settings
- `agent.yaml` - Node Agent settings
- `gateway.yaml` - API Gateway settings
- `llm-engine.yaml` - LLM Scheduling Engine settings

### Common Configuration Options

**Database Connection** (in all service configs):
```yaml
database:
  host: "localhost"
  port: 5432
  user: "llmsched"
  password: "llmsched123"
  database: "llmsched"
  sslmode: "disable"
```

**NATS Connection** (in all service configs):
```yaml
message_bus:
  urls:
    - "nats://localhost:4222"
```

**Logging** (in all service configs):
```yaml
logging:
  level: "info"  # Options: debug, info, warn, error
  format: "json" # Options: json, console
```

## Performance Tips

1. **Use PostgreSQL Connection Pooling**: For production, configure `max_connections` in PostgreSQL

2. **Enable GPU for LLM**: If you have a GPU, configure `device: "cuda"` in `llm-engine.yaml`

3. **Adjust Log Levels**: Set `level: "error"` in production to reduce log volume

4. **Monitor Resource Usage**: Use `htop` or `docker stats` to monitor system resources

5. **Scale Horizontally**: Run multiple node agents on different machines

## Security Considerations

**For production deployments:**

1. **Change default passwords**: Update database credentials in all config files

2. **Enable SSL/TLS**: Configure PostgreSQL and NATS to use encrypted connections

3. **Use firewalls**: Restrict access to ports 9091-9093 to trusted networks only

4. **API Authentication**: Add authentication middleware to the API Gateway

5. **Secure NATS**: Configure NATS with authentication and authorization

## Next Steps

- Read [README.md](README.md) for API usage examples
- Check [consolidated-documentation.md](consolidated-documentation.md) for architecture details
- See [WINDOWS_STARTUP_GUIDE.md](WINDOWS_STARTUP_GUIDE.md) for Windows node setup

## Support

For issues and questions:
- Check the logs in `logs/` directory
- Review the troubleshooting section above
- Consult the main documentation in [README.md](README.md)
