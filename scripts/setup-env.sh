#!/bin/bash

# LLM Scheduler Environment Setup Script

# Go environment
export PATH=$PATH:/usr/local/go/bin
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin

# Python environment
export PATH=/usr/local/bin:$PATH

# Build flags
export MAKEFLAGS="-j$(nproc)"

echo "LLM Scheduler build environment configured"
echo ""
echo "Go version: $(go version)"
echo "Python version: $(python3.11 --version)"
echo "Protoc version: $(protoc --version)"
echo "Docker version: $(docker --version)"
echo ""
echo "Services status:"
echo "PostgreSQL: $(systemctl is-active postgresql)"
echo "NATS: $(systemctl is-active nats)"
echo "Docker: $(systemctl is-active docker)"
