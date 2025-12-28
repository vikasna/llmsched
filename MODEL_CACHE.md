# Model Cache Information

## Overview

This project uses TinyLlama-1.1B-Chat-v1.0 for intelligent job scheduling. Due to the large size of machine learning models (~638MB), the model files are **NOT** included in the git repository.

## Model Storage

The model is automatically downloaded and cached by HuggingFace Transformers library in:

**Linux/macOS:**
```
~/.cache/huggingface/hub/
```

**Windows:**
```
%USERPROFILE%\.cache\huggingface\hub\
```

## Downloading the Model

### Automated Download (Recommended)

Use the provided download script:

**Linux/macOS:**
```bash
./scripts/download-model.sh
```

**Windows (PowerShell):**
```powershell
.\scripts\download-model.ps1
```

### Manual Download

If the script doesn't work, you can download manually:

```bash
python3.11 -c "from transformers import AutoModelForCausalLM, AutoTokenizer; \
AutoTokenizer.from_pretrained('TinyLlama/TinyLlama-1.1B-Chat-v1.0'); \
AutoModelForCausalLM.from_pretrained('TinyLlama/TinyLlama-1.1B-Chat-v1.0')"
```

## What Gets Ignored by Git

The `.gitignore` file is configured to exclude:

### Model and Cache Directories
- `.cache/` - HuggingFace cache directory
- `huggingface/` - Model storage
- `.huggingface/` - Alternative cache location
- `models/` - Local model directory
- `transformers_cache/` - Transformers cache

### PyTorch Files
- `.torch/` - PyTorch cache
- `*.pth` - PyTorch model weights
- `*.pt` - PyTorch tensors
- `*.ckpt` - Model checkpoints

### Runtime Files
- `logs/` - Service logs and output
- `*.pid` - Process ID files
- `*.log` - Log files

### Python Cache
- `__pycache__/` - Python bytecode cache
- `*.pyc` - Compiled Python files
- `.Python` - Python virtual environment

## Model Information

**Model**: TinyLlama-1.1B-Chat-v1.0
**Size**: ~638 MB (compressed), ~1.2 GB (on disk)
**Source**: HuggingFace Model Hub
**URL**: https://huggingface.co/TinyLlama/TinyLlama-1.1B-Chat-v1.0
**License**: Apache 2.0

## Disk Space Requirements

Make sure you have enough free disk space:

- **Model cache**: ~1.5 GB
- **PyTorch cache**: ~500 MB
- **Total minimum**: ~2 GB free space recommended

## Offline Usage

Once the model is downloaded and cached:

1. The model files are stored locally
2. No internet connection needed for subsequent runs
3. The cache persists across system restarts
4. Multiple projects can share the same cache

## Clearing the Cache

If you need to free up disk space or re-download the model:

**Linux/macOS:**
```bash
rm -rf ~/.cache/huggingface/hub/models--TinyLlama*
```

**Windows:**
```powershell
Remove-Item -Recurse -Force "$env:USERPROFILE\.cache\huggingface\hub\models--TinyLlama*"
```

Then run the download script again.

## Troubleshooting

### Download Fails

**Issue**: Network timeout or connection error

**Solution**:
1. Check internet connectivity
2. Try downloading from a different network
3. Use a VPN if HuggingFace is blocked
4. Manually download from mirror sites

### Permission Denied

**Issue**: Cannot write to cache directory

**Solution**:
```bash
# Linux/macOS
chmod -R u+w ~/.cache/huggingface/

# Windows (PowerShell as Admin)
icacls "$env:USERPROFILE\.cache\huggingface" /grant ${env:USERNAME}:F /T
```

### Disk Space Error

**Issue**: Not enough space for model download

**Solution**:
1. Free up disk space (need ~2GB)
2. Change cache location:
   ```bash
   export HF_HOME="/path/to/larger/disk"
   ./scripts/download-model.sh
   ```

### Model Not Found

**Issue**: LLM Engine can't find the model

**Solution**:
1. Verify model is downloaded: `ls -la ~/.cache/huggingface/hub/`
2. Re-run download script
3. Check environment variables:
   ```bash
   echo $HF_HOME
   echo $TRANSFORMERS_CACHE
   ```

## Custom Cache Location

To use a custom cache location:

```bash
# Set environment variable
export HF_HOME="/custom/path/to/cache"
export TRANSFORMERS_CACHE="$HF_HOME/hub"

# Download model
./scripts/download-model.sh

# Update your shell profile to make it permanent
echo 'export HF_HOME="/custom/path/to/cache"' >> ~/.bashrc
```

## Version Control

These model-related items are excluded from version control:

```gitignore
# Model caches
.cache/
*.cache/
huggingface/
.huggingface/
models/

# PyTorch
.torch/
*.pth
*.pt
*.ckpt

# Transformers
transformers_cache/
```

This ensures:
- Repository stays lightweight
- Faster clone/pull operations
- No large file storage costs
- Each developer manages their own cache

## CI/CD Considerations

For automated builds and deployments:

1. **Download in CI pipeline**: Add model download step before running tests
2. **Cache between builds**: Use CI cache to avoid re-downloading
3. **Pre-baked images**: Include model in Docker images for production

Example CI step:
```yaml
- name: Download ML Model
  run: ./scripts/download-model.sh
  cache:
    key: llm-model-cache
    paths:
      - ~/.cache/huggingface/
```

## See Also

- [README.md](README.md) - Main project documentation
- [LINUX_STARTUP_GUIDE.md](LINUX_STARTUP_GUIDE.md) - Linux setup guide
- [WINDOWS_STARTUP_GUIDE.md](WINDOWS_STARTUP_GUIDE.md) - Windows setup guide
