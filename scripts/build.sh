#!/bin/bash

set -e

echo "Building LLM Scheduler components..."

# Ensure Go environment is set
source /etc/profile.d/go.sh

# Build Job Queue Manager
echo "Building Job Queue Manager..."
go build -o bin/job-queue cmd/job-queue/main.go

# Build Resource Manager
echo "Building Resource Manager..."
go build -o bin/resource-manager cmd/resource-manager/main.go

# Build Node Agent
echo "Building Node Agent..."
go build -o bin/node-agent cmd/node-agent/main.go

# Build Job Dispatcher
echo "Building Job Dispatcher..."
go build -o bin/dispatcher cmd/dispatcher/main.go

# Build API Gateway
echo "Building API Gateway..."
go build -o bin/gateway cmd/gateway/main.go

echo "Build complete! Binaries in ./bin/"
ls -lh bin/
