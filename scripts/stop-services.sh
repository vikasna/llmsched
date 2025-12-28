#!/bin/bash

echo "Stopping LLM Scheduler services..."

# Function to stop a service
stop_service() {
    local name=$1
    local pidfile="logs/${name}.pid"

    if [ -f "$pidfile" ]; then
        pid=$(cat "$pidfile")
        if ps -p $pid > /dev/null 2>&1; then
            echo "Stopping $name (PID: $pid)..."
            kill $pid
            sleep 1

            # Force kill if still running
            if ps -p $pid > /dev/null 2>&1; then
                echo "Force stopping $name..."
                kill -9 $pid
            fi
        fi
        rm -f "$pidfile"
    fi
}

# Stop all services
stop_service "llm-engine"
stop_service "gateway"
stop_service "node-agent"
stop_service "dispatcher"
stop_service "resource-manager"
stop_service "job-queue"

echo "All services stopped"
