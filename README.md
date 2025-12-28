# LLM Scheduler

An intelligent job scheduling system for compute clusters that uses a lightweight language model (TinyLlama-1.1B) to make scheduling decisions.

## Quick Start

### Prerequisites

- Ubuntu 22.04 LTS (or AlmaLinux 8.10)
- Go 1.21+
- Python 3.11+
- PostgreSQL 15+
- NATS 2.9+
- Docker 24+

### Setup

1. Initialize the environment:
```bash
source scripts/setup-env.sh
```

2. Initialize the database:
```bash
./scripts/init-db.sh
```

3. Build all components:
```bash
./scripts/build.sh
```

### Running Services

Start services in dependency order:

```bash
# 1. Infrastructure (PostgreSQL, NATS) - already running
# 2. Job Queue Manager
./bin/job-queue --config configs/jobqueue.yaml

# 3. Resource Manager
./bin/resource-manager --config configs/resource-manager.yaml

# 4. LLM Scheduling Engine
cd python/llm_engine
python3.11 -m llm_engine.service

# 5. Job Dispatcher
./bin/dispatcher --config configs/dispatcher.yaml

# 6. API Gateway
./bin/api-gateway --config configs/gateway.yaml

# 7. Node Agent (on execution nodes)
./bin/node-agent --config configs/agent.yaml
```

## Development

See [CLAUDE.md](CLAUDE.md) for detailed development guidance and [consolidated-documentation.md](consolidated-documentation.md) for complete system documentation.

## Architecture

- **Control Plane**: API Gateway, Job Queue Manager, LLM Engine, Resource Manager, Job Dispatcher
- **Data Plane**: Node Agents (Linux and Windows support for execution nodes)
- **Infrastructure**: PostgreSQL, NATS, MinIO

## License

See LICENSE file for details.
