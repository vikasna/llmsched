# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

LLM Scheduler is an intelligent job scheduling system for compute clusters that uses a lightweight language model (TinyLlama-1.1B) to make scheduling decisions. The system consists of microservices written in Go and Python that manage job submission, scheduling, and execution across distributed nodes.

## System Architecture

The system is divided into:
- **Control Plane**: API Gateway, Job Queue Manager, LLM Scheduling Engine, Resource Manager, Job Dispatcher
- **Data Plane**: Node Agents (running on execution nodes)
- **Infrastructure**: PostgreSQL, NATS message bus, MinIO object storage

## Technology Stack

- **Go 1.21+**: API Gateway, Job Queue Manager, Resource Manager, Job Dispatcher, Node Agent
- **Python 3.11+**: LLM Scheduling Engine
- **PostgreSQL 15+**: Job metadata and node registry
- **NATS 2.9+**: Message bus for event-driven communication
- **Docker 24+**: Container runtime for job execution
- **Protocol Buffers**: gRPC service definitions

## Project Structure

```
llmsched/
├── api/v1/              # Protocol buffer definitions
├── cmd/                 # Main application entry points
│   ├── api-gateway/
│   ├── job-queue/
│   ├── llm-engine/
│   ├── resource-manager/
│   ├── dispatcher/
│   └── node-agent/
├── pkg/                 # Shared Go libraries
│   ├── msgbus/         # NATS message bus client
│   ├── grpcclient/     # gRPC client utilities
│   ├── models/         # Data models
│   └── config/         # Configuration management
├── internal/           # Component-specific implementation
│   ├── gateway/
│   ├── jobqueue/
│   ├── resourcemgr/
│   ├── dispatcher/
│   └── agent/
├── python/             # Python components
│   └── llm_engine/
├── configs/            # Configuration files
├── sql/                # Database schemas
└── scripts/            # Build and deployment scripts
```

## Build Commands

### Generate Protocol Buffers

```bash
# Generate Go and Python code from .proto files
./scripts/proto-gen.sh
```

### Build Go Components

```bash
# Build all components
./scripts/build.sh

# Or build individually
go build -o bin/api-gateway cmd/api-gateway/main.go
go build -o bin/job-queue cmd/job-queue/main.go
go build -o bin/resource-manager cmd/resource-manager/main.go
go build -o bin/dispatcher cmd/dispatcher/main.go
go build -o bin/node-agent cmd/node-agent/main.go
```

### Build Python LLM Engine

```bash
cd python/llm_engine
python3.11 -m venv venv
source venv/bin/activate
pip install -r requirements.txt
```

### Download LLM Model

```bash
# Download TinyLlama 1.1B (4-bit quantized)
mkdir -p models
wget https://huggingface.co/TheBloke/TinyLlama-1.1B-Chat-v1.0-GGUF/resolve/main/tinyllama-1.1b-chat-v1.0.Q4_K_M.gguf \
     -O models/tinyllama-1.1b-q4.gguf
```

## Database Setup

```bash
# Start PostgreSQL
docker run -d --name llmsched-postgres \
  -e POSTGRES_DB=llmsched \
  -e POSTGRES_USER=llmsched \
  -e POSTGRES_PASSWORD=llmsched123 \
  -p 5432:5432 \
  postgres:15-alpine

# Run migrations
psql -h localhost -U llmsched -d llmsched -f sql/migrations/001_init.sql
```

## Message Bus Setup

```bash
# Start NATS with JetStream
docker run -d --name llmsched-nats \
  -p 4222:4222 \
  -p 8222:8222 \
  nats:2.9-alpine -js
```

## Running Services

Services must be started in dependency order:

```bash
# 1. Infrastructure (PostgreSQL, NATS) - start these first
# 2. Job Queue Manager (depends on PostgreSQL, NATS)
./bin/job-queue --config configs/jobqueue.yaml

# 3. Resource Manager (depends on PostgreSQL, NATS)
./bin/resource-manager --config configs/resource-manager.yaml

# 4. LLM Scheduling Engine (depends on Job Queue, Resource Manager)
cd python/llm_engine && python -m llm_engine.service

# 5. Job Dispatcher (depends on Job Queue, Resource Manager, NATS)
./bin/dispatcher --config configs/dispatcher.yaml

# 6. API Gateway (depends on Job Queue, Resource Manager)
./bin/api-gateway --config configs/gateway.yaml

# 7. Node Agent (on execution nodes, depends on Dispatcher)
./bin/node-agent --config configs/agent.yaml
```

## Docker Compose Deployment

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all services
docker-compose down
```

## Key Architecture Patterns

### Communication Patterns

- **Synchronous (gRPC)**: Used for request-response operations between control plane components
- **Asynchronous (NATS)**: Used for event publishing (job lifecycle, metrics, heartbeats)
- **Polling**: LLM Engine polls Job Queue Manager for pending jobs every 10 seconds

### Data Flow

1. **Job Submission**: Client → API Gateway → Job Queue Manager → Database
2. **Scheduling**: LLM Engine polls Job Queue → builds context → makes decision → updates Job Queue
3. **Execution**: Job Dispatcher receives assignment → sends to Node Agent → Node Agent executes
4. **Monitoring**: Node Agent → NATS events → Job Dispatcher → updates Job Queue

### Job States

Jobs progress through states: `pending → scheduled → running → completed/failed/cancelled`

## Core Dependencies

### Go Libraries

- gRPC: `google.golang.org/grpc` v1.59.0
- Protocol Buffers: `google.golang.org/protobuf` v1.31.0
- HTTP: `github.com/gin-gonic/gin` v1.9.1
- WebSocket: `github.com/gorilla/websocket` v1.5.1
- Database: `github.com/lib/pq` v1.10.9, `github.com/jmoiron/sqlx` v1.3.5
- Docker: `github.com/docker/docker/client` v24.0.0
- NATS: `github.com/nats-io/nats.go` v1.31.0
- Logging: `go.uber.org/zap` v1.26.0
- Config: `github.com/spf13/viper` v1.18.0

### Python Libraries

- LLM: `llama-cpp-python` 0.2.20
- API: `fastapi` 0.104.1, `uvicorn` 0.24.0
- gRPC: `grpcio` 1.60.0, `grpcio-tools` 1.60.0
- Data: `pydantic` 2.5.0, `numpy` 1.26.2

## LLM Scheduling Engine Details

The LLM Engine uses TinyLlama-1.1B (4-bit quantized GGUF) for scheduling decisions:
- Model size: ~700MB on disk, 1-2GB RAM
- Inference speed: 20-50 tokens/sec on CPU
- Context window: 2048 tokens
- Temperature: 0.1 (low for consistent decisions)
- Max tokens: 300

The engine builds a scheduling context containing job requirements, cluster state, and node availability, then prompts the LLM to decide which node should run the job.

## Database Schema

Key tables:
- `jobs`: Job metadata, state, resources, dependencies, scheduling decisions
- `nodes`: Node registry, resources, health status, capabilities
- `job_logs`: Job execution logs (TimescaleDB time-series)
- `metrics`: System and job metrics (TimescaleDB)

## NATS Subject Hierarchy

- `job.submitted` - New job submitted
- `job.scheduled` - Job assigned to node
- `job.started` - Job execution started
- `job.completed` - Job completed successfully
- `job.failed` - Job failed
- `job.{id}.logs` - Log stream for specific job
- `node.heartbeat` - Node heartbeat
- `node.registered` - New node joined
- `node.offline` - Node went offline

## Configuration

All components use YAML configuration files in `configs/`. Configuration supports environment variable substitution (e.g., `${JWT_SECRET}`).

## Testing

```bash
# Run Go tests
go test ./...

# Run tests for specific component
go test ./internal/jobqueue/...

# Run Python tests
cd python/llm_engine
pytest

# Integration tests
./scripts/integration-test.sh
```

## Platform Support

### Control Plane (Linux only)
All control plane components (API Gateway, Job Queue Manager, LLM Engine, Resource Manager, Job Dispatcher) must run on Linux:
- AlmaLinux 8.10
- CentOS 7.x (requires additional setup - see consolidated-documentation.md)
- Ubuntu 22.04 LTS

### Execution Nodes (Linux and Windows)
Node Agent can run on both Linux and Windows for job execution:

**Linux:**
- AlmaLinux 8.10
- Ubuntu 22.04 LTS
- CentOS 7.x

**Windows:**
- Windows Server 2019/2022
- Windows 10/11 (for development/testing)
- Requires Docker Desktop or Podman for container support

## Important Implementation Notes

- Always enable Developer Toolset 9 on CentOS 7 before building
- Go components should use structured logging with zap
- Python components should use asyncio for concurrent operations
- All gRPC services should implement health checks
- Node Agent requires Docker socket access (`/var/run/docker.sock` on Linux, named pipe on Windows)
- LLM model path must be configured in `configs/llm-engine.yaml`
- Windows Node Agents must handle path separators correctly and use Windows-compatible Docker commands
