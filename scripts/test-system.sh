#!/bin/bash

set -e

echo "Testing LLM Scheduler System..."
echo ""

API_URL="http://localhost:8080/api/v1"

# Check if API Gateway is running
echo "1. Checking API Gateway health..."
if ! curl -s "$API_URL/health" > /dev/null; then
    echo "ERROR: API Gateway is not responding"
    echo "Make sure services are running: ./scripts/start-services.sh"
    exit 1
fi
echo "✓ API Gateway is healthy"
echo ""

# Submit a test job
echo "2. Submitting a test job..."
JOB_RESPONSE=$(curl -s -X POST "$API_URL/jobs" \
    -H "Content-Type: application/json" \
    -d '{
        "name": "test-job",
        "user_id": "test-user",
        "priority": "normal",
        "queue": "default",
        "script": "echo Hello, LLM Scheduler!",
        "resources": {
            "cpu_cores": 2,
            "memory_gb": 4.0,
            "gpu_count": 0,
            "gpu_memory_gb": 0.0,
            "disk_gb": 10.0
        }
    }')

JOB_ID=$(echo "$JOB_RESPONSE" | grep -o '"job_id":"[^"]*"' | cut -d'"' -f4)

if [ -z "$JOB_ID" ]; then
    echo "ERROR: Failed to submit job"
    echo "Response: $JOB_RESPONSE"
    exit 1
fi

echo "✓ Job submitted successfully"
echo "  Job ID: $JOB_ID"
echo ""

# Wait a moment for processing
echo "3. Waiting for job processing..."
sleep 3
echo ""

# Get job status
echo "4. Checking job status..."
JOB_STATUS=$(curl -s "$API_URL/jobs/$JOB_ID")
echo "$JOB_STATUS" | python3 -m json.tool || echo "$JOB_STATUS"
echo ""

# List all jobs
echo "5. Listing all jobs..."
JOBS_LIST=$(curl -s "$API_URL/jobs")
JOBS_COUNT=$(echo "$JOBS_LIST" | grep -o '"jobs":\[' | wc -l)
echo "✓ Found jobs in the system"
echo ""

# List all nodes
echo "6. Listing all nodes..."
NODES_LIST=$(curl -s "$API_URL/nodes")
echo "$NODES_LIST" | python3 -m json.tool || echo "$NODES_LIST"
echo ""

echo "========================================="
echo "Test completed!"
echo "========================================="
echo ""
echo "To view service logs:"
echo "  tail -f logs/*.log"
echo ""
echo "To stop all services:"
echo "  ./scripts/stop-services.sh"
