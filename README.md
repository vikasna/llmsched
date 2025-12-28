# LLM Scheduler

An intelligent job scheduling system powered by Large Language Models (LLM). Uses TinyLlama-1.1B to make smart scheduling decisions based on job requirements and available resources.

## Architecture

The system consists of the following components:

### Control Plane (Linux only)
- **API Gateway**: REST API interface (HTTP on port 8080)
- **Job Queue Manager**: Job submission and queue management (gRPC on port 9091)
- **Resource Manager**: Node and resource tracking (gRPC on port 9092)
- **Job Dispatcher**: Job execution orchestration (gRPC on port 9093)
- **LLM Scheduling Engine**: AI-powered scheduling decisions (Python)

### Execution Nodes (Linux/Windows)
- **Node Agent**: Reports resources and executes jobs

## Technology Stack

- **Languages**: Go 1.21, Python 3.11
- **Communication**: gRPC, NATS (message bus)
- **Database**: PostgreSQL 14
- **LLM**: TinyLlama-1.1B (via Hugging Face Transformers)
- **Container Runtime**: Docker

## Prerequisites

### System Requirements
- AlmaLinux 8.10 or compatible Linux distribution
- 4GB+ RAM (8GB+ recommended for LLM)
- 10GB+ disk space

### Required Software
- Go 1.21+
- Python 3.11+
- PostgreSQL 14+
- NATS Server 2.9+
- Docker 29+
- Protocol Buffers compiler 4.25+

## Quick Start

### 1. Environment Setup

The repository includes setup scripts for AlmaLinux 8.10:

```bash
# Install all dependencies
sudo ./scripts/setup-env.sh

# Verify installation
./scripts/verify-environment.sh
```

### 2. Build

```bash
# Build all Go components
./scripts/build.sh

# Install Python dependencies
cd llm-engine
pip install -r requirements.txt
cd ..

# Download LLM model (TinyLlama-1.1B, ~638MB)
./scripts/download-model.sh
```

**Note**: The model download is required before starting the LLM Scheduling Engine. The script will download and cache TinyLlama-1.1B-Chat-v1.0 (~638MB) in `~/.cache/huggingface/`. This is a one-time download.

### 3. Database Setup

```bash
# Initialize database (PostgreSQL must be running)
PGPASSWORD=llmsched123 psql -U llmsched -d llmsched -f sql/migrations/001_init.sql
```

### 4. Start Services

```bash
# Start all services
./scripts/start-services.sh

# Check logs
tail -f logs/*.log
```

### 5. Test the System

```bash
# Run system tests
./scripts/test-system.sh
```

### 6. Stop Services

```bash
./scripts/stop-services.sh
```

## Configuration

Configuration files are located in `configs/`:

- `jobqueue.yaml` - Job Queue Manager configuration
- `resource-manager.yaml` - Resource Manager configuration
- `dispatcher.yaml` - Job Dispatcher configuration
- `agent.yaml` - Node Agent configuration
- `gateway.yaml` - API Gateway configuration
- `llm-engine.yaml` - LLM Scheduling Engine configuration

## API Usage

### Submit a Job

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

### Get Job Status

```bash
curl http://localhost:8080/api/v1/jobs/{job_id}
```

### List Jobs

```bash
# All jobs
curl http://localhost:8080/api/v1/jobs

# Filter by status
curl http://localhost:8080/api/v1/jobs?status=pending

# Filter by user
curl http://localhost:8080/api/v1/jobs?user_id=user123
```

### Cancel a Job

```bash
curl -X DELETE http://localhost:8080/api/v1/jobs/{job_id}
```

### List Nodes

```bash
# All nodes
curl http://localhost:8080/api/v1/nodes

# Filter by status
curl http://localhost:8080/api/v1/nodes?status=online

# Filter by pool
curl http://localhost:8080/api/v1/nodes?pool=gpu-pool
```

## Project Structure

```
llmsched/
├── api/v1/                 # Protocol Buffer definitions
│   ├── job.proto
│   ├── node.proto
│   ├── scheduler.proto
│   └── dispatcher.proto
├── cmd/                    # Main applications
│   ├── gateway/
│   ├── job-queue/
│   ├── resource-manager/
│   ├── dispatcher/
│   └── node-agent/
├── internal/               # Private application code
│   ├── gateway/
│   ├── jobqueue/
│   ├── resourcemgr/
│   ├── dispatcher/
│   └── agent/
├── pkg/                    # Public libraries
│   ├── config/
│   ├── msgbus/
│   ├── models/
│   └── pb/                 # Generated protobuf code
├── llm-engine/             # Python LLM scheduling engine
│   ├── scheduler.py
│   └── requirements.txt
├── configs/                # Configuration files
├── sql/migrations/         # Database migrations
├── scripts/                # Helper scripts
│   ├── build.sh
│   ├── proto-gen.sh
│   ├── start-services.sh
│   ├── stop-services.sh
│   └── test-system.sh
└── bin/                    # Compiled binaries
```

## How It Works

1. **Job Submission**: User submits a job via API Gateway
2. **Queue Management**: Job Queue Manager stores job in database and publishes event
3. **LLM Scheduling**: LLM Engine receives event, analyzes requirements and available nodes
4. **Node Selection**: TinyLlama selects the best node based on resources and priorities
5. **Job Dispatch**: Dispatcher assigns job to selected node
6. **Execution**: Node Agent executes job and reports status
7. **Status Updates**: Job status is updated throughout the lifecycle

## LLM Integration

The system uses TinyLlama-1.1B for intelligent scheduling decisions. The LLM considers:

- Job resource requirements (CPU, memory, GPU)
- Job priority and queue
- Node availability and current load
- Historical performance data (future enhancement)

The LLM provides reasoning for its scheduling decisions, which is stored with the job for audit purposes.

## Development

### Generate Protocol Buffers

```bash
./scripts/proto-gen.sh
```

### Build Individual Components

```bash
source /etc/profile.d/go.sh

# Build specific component
go build -o bin/job-queue cmd/job-queue/main.go
go build -o bin/resource-manager cmd/resource-manager/main.go
go build -o bin/dispatcher cmd/dispatcher/main.go
go build -o bin/node-agent cmd/node-agent/main.go
go build -o bin/gateway cmd/gateway/main.go
```

### Run Individual Services

```bash
# Job Queue Manager
./bin/job-queue -config configs/jobqueue.yaml

# Resource Manager
./bin/resource-manager -config configs/resource-manager.yaml

# Job Dispatcher
./bin/dispatcher -config configs/dispatcher.yaml

# Node Agent
./bin/node-agent -config configs/agent.yaml

# API Gateway
./bin/gateway -config configs/gateway.yaml

# LLM Engine
cd llm-engine && python3.11 scheduler.py
```

## Platform Support

- **Control Plane**: Linux only (tested on AlmaLinux 8.10 and Ubuntu 22.04)
- **Execution Nodes**: Linux and Windows (Node Agent supports both)

## Troubleshooting

### Services won't start

Check that all dependencies are running:
```bash
# Check PostgreSQL
systemctl status postgresql

# Check NATS
pgrep nats-server

# Check Docker
docker --version
```

### Database connection errors

Verify database credentials in config files and ensure PostgreSQL is accepting connections:
```bash
PGPASSWORD=llmsched123 psql -U llmsched -h localhost -d llmsched -c "SELECT 1"
```

### LLM Engine not loading model

The first run will download TinyLlama (~638MB). Ensure you have:
- Sufficient disk space
- Internet connectivity
- Hugging Face access (no token required for public models)

### Check service logs

All logs are written to the `logs/` directory:
```bash
tail -f logs/job-queue.log
tail -f logs/resource-manager.log
tail -f logs/dispatcher.log
tail -f logs/node-agent.log
tail -f logs/gateway.log
tail -f logs/llm-engine.log
```

## Documentation

- [CLAUDE.md](CLAUDE.md) - Development guidance for Claude Code
- [consolidated-documentation.md](consolidated-documentation.md) - Complete system design

## License

This project is for educational and demonstration purposes.
