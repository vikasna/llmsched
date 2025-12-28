# LLM Scheduler - Model Download Script (PowerShell)
# Downloads TinyLlama-1.1B-Chat-v1.0 model for the LLM Scheduling Engine

Write-Host "=========================================" -ForegroundColor Cyan
Write-Host "LLM Scheduler - Model Download Script" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host ""
Write-Host "This script downloads TinyLlama-1.1B-Chat-v1.0 model"
Write-Host "Model size: ~638 MB"
Write-Host ""

# Check if Python is available
$pythonCmd = $null
foreach ($cmd in @("python3.11", "python3", "python")) {
    if (Get-Command $cmd -ErrorAction SilentlyContinue) {
        $pythonCmd = $cmd
        break
    }
}

if (-not $pythonCmd) {
    Write-Host "ERROR: Python not found" -ForegroundColor Red
    Write-Host "Please install Python 3.11 or higher" -ForegroundColor Red
    exit 1
}

Write-Host "Using Python: $pythonCmd" -ForegroundColor Green

# Check Python version
$pythonVersion = & $pythonCmd --version 2>&1
Write-Host "Python version: $pythonVersion"
Write-Host ""

# Check if required packages are installed
Write-Host "Checking Python dependencies..."
& $pythonCmd -c "import transformers" 2>$null
if ($LASTEXITCODE -ne 0) {
    Write-Host "Installing required Python packages..." -ForegroundColor Yellow
    Set-Location llm-engine
    & $pythonCmd -m pip install -r requirements.txt --quiet
    Set-Location ..
}

Write-Host "✓ Python dependencies ready" -ForegroundColor Green
Write-Host ""

# Set cache directory
$HF_HOME = if ($env:HF_HOME) { $env:HF_HOME } else { "$env:USERPROFILE\.cache\huggingface" }
$env:HF_HOME = $HF_HOME
$env:TRANSFORMERS_CACHE = if ($env:TRANSFORMERS_CACHE) { $env:TRANSFORMERS_CACHE } else { "$HF_HOME\hub" }

Write-Host "Model will be cached in: $env:TRANSFORMERS_CACHE"
Write-Host ""

# Download the model
Write-Host "Downloading TinyLlama-1.1B-Chat-v1.0..." -ForegroundColor Cyan
Write-Host "This may take several minutes depending on your internet connection..."
Write-Host ""

$pythonScript = @'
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
'@

& $pythonCmd -c $pythonScript

if ($LASTEXITCODE -eq 0) {
    Write-Host ""
    Write-Host "=========================================" -ForegroundColor Green
    Write-Host "✓ Model download complete!" -ForegroundColor Green
    Write-Host "=========================================" -ForegroundColor Green
    Write-Host ""
    Write-Host "The model is now cached locally and ready to use."
    Write-Host "You can start the LLM Scheduling Engine with:"
    Write-Host "  cd llm-engine"
    Write-Host "  python scheduler.py"
    Write-Host ""
} else {
    Write-Host ""
    Write-Host "=========================================" -ForegroundColor Red
    Write-Host "✗ Model download failed!" -ForegroundColor Red
    Write-Host "=========================================" -ForegroundColor Red
    Write-Host ""
    Write-Host "Please check your internet connection and try again."
    Write-Host "If the problem persists, you can download manually using Python:"
    Write-Host '  python -c "from transformers import AutoModelForCausalLM; AutoModelForCausalLM.from_pretrained(\"TinyLlama/TinyLlama-1.1B-Chat-v1.0\")"'
    Write-Host ""
    exit 1
}
