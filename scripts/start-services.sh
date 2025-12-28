#!/bin/bash

set -e

echo "Starting LLM Scheduler services..."

# Ensure binaries are built
if [ ! -f "bin/job-queue" ]; then
    echo "Binaries not found. Building..."
    ./scripts/build.sh
fi

# Create logs directory
mkdir -p logs

# Start NATS server (should already be running)
if ! pgrep -x "nats-server" > /dev/null; then
    echo "Starting NATS server..."
    nats-server > logs/nats.log 2>&1 &
    sleep 2
fi

# Start Job Queue Manager
echo "Starting Job Queue Manager..."
./bin/job-queue -config configs/jobqueue.yaml > logs/job-queue.log 2>&1 &
echo $! > logs/job-queue.pid
sleep 1

# Start Resource Manager
echo "Starting Resource Manager..."
./bin/resource-manager -config configs/resource-manager.yaml > logs/resource-manager.log 2>&1 &
echo $! > logs/resource-manager.pid
sleep 1

# Start Job Dispatcher
echo "Starting Job Dispatcher..."
./bin/dispatcher -config configs/dispatcher.yaml > logs/dispatcher.log 2>&1 &
echo $! > logs/dispatcher.pid
sleep 1

# Start Node Agent
echo "Starting Node Agent..."
./bin/node-agent -config configs/agent.yaml > logs/node-agent.log 2>&1 &
echo $! > logs/node-agent.pid
sleep 1

# Start API Gateway
echo "Starting API Gateway..."
./bin/gateway -config configs/gateway.yaml > logs/gateway.log 2>&1 &
echo $! > logs/gateway.pid
sleep 1

# Start LLM Scheduling Engine
echo "Starting LLM Scheduling Engine..."
cd llm-engine
python3.11 scheduler.py > ../logs/llm-engine.log 2>&1 &
echo $! > ../logs/llm-engine.pid
cd ..
sleep 2

echo "All services started!"
echo ""
echo "Service endpoints:"
echo "  - API Gateway: http://localhost:8080"
echo "  - Job Queue Manager (gRPC): localhost:9091"
echo "  - Resource Manager (gRPC): localhost:9092"
echo "  - Job Dispatcher (gRPC): localhost:9093"
echo ""
echo "Logs are available in the logs/ directory"
echo ""
echo "To stop all services, run: ./scripts/stop-services.sh"
