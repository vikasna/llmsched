#!/bin/bash

# Source environment
if [ -f /etc/profile.d/go.sh ]; then
    source /etc/profile.d/go.sh
fi

echo "======================================"
echo "LLM Scheduler Environment Verification"
echo "======================================"
echo ""

ERRORS=0

# Check OS
echo "1. Operating System"
cat /etc/os-release | grep PRETTY_NAME
uname -m
echo ""

# Check Go
echo "2. Go Installation"
if command -v go &> /dev/null; then
    go version
    echo "✓ Go installed"
else
    echo "✗ Go not found"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# Check Python
echo "3. Python Installation"
if command -v python3.11 &> /dev/null; then
    python3.11 --version
    echo "✓ Python 3.11 installed"
else
    echo "✗ Python 3.11 not found"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# Check Protocol Buffers
echo "4. Protocol Buffers"
if command -v protoc &> /dev/null; then
    protoc --version
    echo "✓ Protoc installed"
else
    echo "✗ Protoc not found"
    ERRORS=$((ERRORS + 1))
fi

# Check Go protobuf plugins
if command -v protoc-gen-go &> /dev/null; then
    echo "✓ protoc-gen-go installed"
else
    echo "✗ protoc-gen-go not found"
    ERRORS=$((ERRORS + 1))
fi

if command -v protoc-gen-go-grpc &> /dev/null; then
    echo "✓ protoc-gen-go-grpc installed"
else
    echo "✗ protoc-gen-go-grpc not found"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# Check Docker
echo "5. Docker Installation"
if command -v docker &> /dev/null; then
    docker --version
    if systemctl is-active --quiet docker; then
        echo "✓ Docker service running"
    else
        echo "✗ Docker service not running"
        ERRORS=$((ERRORS + 1))
    fi
else
    echo "✗ Docker not found"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# Check PostgreSQL
echo "6. PostgreSQL Installation"
if command -v psql &> /dev/null; then
    psql --version
    if systemctl is-active --quiet postgresql; then
        echo "✓ PostgreSQL service running"
        # Test database connection
        if PGPASSWORD=llmsched123 psql -h localhost -U llmsched -d llmsched -c "SELECT 1;" &> /dev/null; then
            echo "✓ LLM Scheduler database accessible"
        else
            echo "✗ Cannot connect to llmsched database"
            ERRORS=$((ERRORS + 1))
        fi
    else
        echo "✗ PostgreSQL service not running"
        ERRORS=$((ERRORS + 1))
    fi
else
    echo "✗ PostgreSQL not found"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# Check NATS
echo "7. NATS Server"
if command -v nats-server &> /dev/null; then
    nats-server --version
    if systemctl is-active --quiet nats; then
        echo "✓ NATS service running"
        # Test NATS connectivity
        if curl -s http://localhost:8222/varz > /dev/null; then
            echo "✓ NATS monitoring endpoint accessible"
        else
            echo "✗ NATS monitoring endpoint not accessible"
            ERRORS=$((ERRORS + 1))
        fi
    else
        echo "✗ NATS service not running"
        ERRORS=$((ERRORS + 1))
    fi
else
    echo "✗ NATS not found"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# Check Development Tools
echo "8. Development Tools"
if command -v gcc &> /dev/null; then
    echo "✓ GCC: $(gcc --version | head -1)"
else
    echo "✗ GCC not found"
    ERRORS=$((ERRORS + 1))
fi

if command -v make &> /dev/null; then
    echo "✓ Make: $(make --version | head -1)"
else
    echo "✗ Make not found"
    ERRORS=$((ERRORS + 1))
fi

if command -v git &> /dev/null; then
    echo "✓ Git: $(git --version)"
else
    echo "✗ Git not found"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# Check Project Structure
echo "9. Project Structure"
if [ -d "api/v1" ]; then
    echo "✓ api/v1 directory exists"
else
    echo "✗ api/v1 directory missing"
    ERRORS=$((ERRORS + 1))
fi

if [ -d "cmd" ]; then
    echo "✓ cmd directory exists"
else
    echo "✗ cmd directory missing"
    ERRORS=$((ERRORS + 1))
fi

if [ -d "pkg" ]; then
    echo "✓ pkg directory exists"
else
    echo "✗ pkg directory missing"
    ERRORS=$((ERRORS + 1))
fi

if [ -d "python/llm_engine" ]; then
    echo "✓ python/llm_engine directory exists"
else
    echo "✗ python/llm_engine directory missing"
    ERRORS=$((ERRORS + 1))
fi

if [ -d "scripts" ]; then
    echo "✓ scripts directory exists"
else
    echo "✗ scripts directory missing"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# Check TinyLlama Model
echo "10. TinyLlama Model"
if [ -f "models/tinyllama-1.1b-q4.gguf" ]; then
    MODEL_SIZE=$(du -h models/tinyllama-1.1b-q4.gguf | cut -f1)
    echo "✓ TinyLlama model downloaded (${MODEL_SIZE})"
else
    echo "✗ TinyLlama model not found"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# Check Scripts
echo "11. Build Scripts"
if [ -f "scripts/build.sh" ] && [ -x "scripts/build.sh" ]; then
    echo "✓ build.sh exists and is executable"
else
    echo "✗ build.sh missing or not executable"
    ERRORS=$((ERRORS + 1))
fi

if [ -f "scripts/proto-gen.sh" ] && [ -x "scripts/proto-gen.sh" ]; then
    echo "✓ proto-gen.sh exists and is executable"
else
    echo "✗ proto-gen.sh missing or not executable"
    ERRORS=$((ERRORS + 1))
fi

if [ -f "scripts/setup-env.sh" ] && [ -x "scripts/setup-env.sh" ]; then
    echo "✓ setup-env.sh exists and is executable"
else
    echo "✗ setup-env.sh missing or not executable"
    ERRORS=$((ERRORS + 1))
fi
echo ""

# Summary
echo "======================================"
echo "Verification Summary"
echo "======================================"
if [ $ERRORS -eq 0 ]; then
    echo "✓ All checks passed! Environment is ready."
    exit 0
else
    echo "✗ $ERRORS check(s) failed. Please review the errors above."
    exit 1
fi
