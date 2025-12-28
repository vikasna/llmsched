#!/bin/bash

set -e

echo "Initializing LLM Scheduler database..."

# Run database migrations
psql -h localhost -U llmsched -d llmsched -f sql/migrations/001_init.sql

echo "Database initialized successfully"
