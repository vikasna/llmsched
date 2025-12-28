#!/bin/bash

set -e

# Source Go environment
if [ -f /etc/profile.d/go.sh ]; then
    source /etc/profile.d/go.sh
fi

PROTO_DIR="api/v1"
GO_OUT="pkg/pb"
PYTHON_OUT="python/pb"

echo "Generating Protocol Buffers..."

mkdir -p ${GO_OUT} ${PYTHON_OUT}

# Generate Go code
protoc --go_out=${GO_OUT} --go_opt=paths=source_relative \
       --go-grpc_out=${GO_OUT} --go-grpc_opt=paths=source_relative \
       ${PROTO_DIR}/*.proto

# Generate Python code
python3.11 -m grpc_tools.protoc -I. \
       --python_out=${PYTHON_OUT} \
       --grpc_python_out=${PYTHON_OUT} \
       ${PROTO_DIR}/*.proto

echo "Protocol buffers generated successfully"
