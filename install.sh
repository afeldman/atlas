#!/bin/bash

# Atlas CLI Installation Script
# Installs atlas globally with all dependencies

set -e

INSTALL_DIR="${HOME}/.deno/bin"
REPO_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"

echo "🚀 Installing Atlas CLI..."
echo "Repository: $REPO_DIR"
echo "Install directory: $INSTALL_DIR"
echo

# Check if Deno is installed
if ! command -v deno &> /dev/null; then
    echo "❌ Deno is not installed"
    echo "Install from: https://deno.land"
    exit 1
fi

echo "✓ Deno found: $(deno --version)"
echo

# Install atlas globally
echo "📦 Installing atlas binary..."
deno install \
  --global \
  --force \
  --name atlas \
  --allow-net \
  --allow-read \
  --allow-write \
  --allow-env \
  "$REPO_DIR/atlas.ts"

echo
echo "✅ Atlas installed successfully!"
echo
echo "Next steps:"
echo "1. Add deno to your PATH (if needed):"
echo "   export PATH=\"${INSTALL_DIR}:\"$PATH"
echo
echo "2. Verify installation:"
echo "   atlas help"
echo
echo "3. Make sure LMStudio or Ollama is running"
echo
echo "4. Try it out:"
echo "   atlas ask \"What is Deno?\""
echo
