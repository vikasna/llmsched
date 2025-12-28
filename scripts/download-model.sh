#!/bin/bash

set -e

echo "========================================="
echo "LLM Scheduler - Model Download Script"
echo "========================================="
echo ""
echo "This script downloads TinyLlama-1.1B-Chat-v1.0 model"
echo "Model size: ~638 MB"
echo ""

# Check if Python 3.11 is available
if ! command -v python3.11 &> /dev/null; then
    echo "ERROR: Python 3.11 not found"
    echo "Please install Python 3.11 first"
    exit 1
fi

# Check if required packages are installed
echo "Checking Python dependencies..."
python3.11 -c "import transformers" 2>/dev/null || {
    echo "Installing required Python packages..."
    cd llm-engine
    python3.11 -m pip install -r requirements.txt --quiet
    cd ..
}

echo "✓ Python dependencies ready"
echo ""

# Set cache directory (optional - uses HuggingFace default if not set)
export HF_HOME="${HF_HOME:-$HOME/.cache/huggingface}"
export TRANSFORMERS_CACHE="${TRANSFORMERS_CACHE:-$HF_HOME/hub}"

echo "Model will be cached in: $TRANSFORMERS_CACHE"
echo ""

# Download the model
echo "Downloading TinyLlama-1.1B-Chat-v1.0..."
echo "This may take several minutes depending on your internet connection..."
echo ""

python3.11 << 'PYTHON_SCRIPT'
import sys
from transformers import AutoTokenizer, AutoModelForCausalLM
import torch

model_name = "TinyLlama/TinyLlama-1.1B-Chat-v1.0"

print(f"Downloading tokenizer for {model_name}...")
try:
    tokenizer = AutoTokenizer.from_pretrained(model_name)
    print("✓ Tokenizer downloaded successfully")
except Exception as e:
    print(f"✗ Error downloading tokenizer: {e}")
    sys.exit(1)

print(f"\nDownloading model {model_name}...")
print("This is the largest download (~638 MB)...")
try:
    # Download for CPU first (smaller)
    model = AutoModelForCausalLM.from_pretrained(
        model_name,
        torch_dtype=torch.float32,
        low_cpu_mem_usage=True
    )
    print("✓ Model downloaded successfully")
except Exception as e:
    print(f"✗ Error downloading model: {e}")
    sys.exit(1)

print("\n✓ All model files downloaded and cached successfully!")
print(f"Model is ready to use.")

PYTHON_SCRIPT

EXIT_CODE=$?

if [ $EXIT_CODE -eq 0 ]; then
    echo ""
    echo "========================================="
    echo "✓ Model download complete!"
    echo "========================================="
    echo ""
    echo "The model is now cached locally and ready to use."
    echo "You can start the LLM Scheduling Engine with:"
    echo "  cd llm-engine"
    echo "  python3.11 scheduler.py"
    echo ""
    echo "Or use the full system startup script:"
    echo "  ./scripts/start-services.sh"
    echo ""
else
    echo ""
    echo "========================================="
    echo "✗ Model download failed!"
    echo "========================================="
    echo ""
    echo "Please check your internet connection and try again."
    echo "If the problem persists, you can download manually:"
    echo "  python3.11 -c 'from transformers import AutoModelForCausalLM; AutoModelForCausalLM.from_pretrained(\"TinyLlama/TinyLlama-1.1B-Chat-v1.0\")'"
    echo ""
    exit 1
fi
