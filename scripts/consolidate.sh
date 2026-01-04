#!/usr/bin/env bash
# Consolidate all model and provider YAML files into single files
# This script combines:
#   - models/*/models.yml -> models.yml
#   - providers/*.yml -> providers.yml

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

cd "$REPO_ROOT"

echo "Consolidating models and providers..."

# Consolidate models
MODELS_OUTPUT="models.yml"
echo "Creating $MODELS_OUTPUT from models/*/models.yml..."

# Remove existing consolidated file if it exists
rm -f "$MODELS_OUTPUT"

# Find all models.yml files and combine them
# Use a separator between files to maintain YAML document boundaries
FIRST=true
for model_file in models/*/models.yml; do
    if [ -f "$model_file" ]; then
        if [ "$FIRST" = true ]; then
            # First file: copy as-is
            cat "$model_file" > "$MODELS_OUTPUT"
            FIRST=false
        else
            # Subsequent files: add separator and content
            echo "" >> "$MODELS_OUTPUT"
            echo "---" >> "$MODELS_OUTPUT"
            cat "$model_file" >> "$MODELS_OUTPUT"
        fi
    fi
done

if [ "$FIRST" = true ]; then
    echo "Warning: No model files found!"
    touch "$MODELS_OUTPUT"
else
    MODEL_COUNT=$(grep -c "^id:" "$MODELS_OUTPUT" || echo "0")
    echo "✓ Created $MODELS_OUTPUT with $MODEL_COUNT models"
fi

# Consolidate providers
PROVIDERS_OUTPUT="providers.yml"
echo "Creating $PROVIDERS_OUTPUT from providers/*.yml..."

# Remove existing consolidated file if it exists
rm -f "$PROVIDERS_OUTPUT"

# Find all provider YAML files and combine them
FIRST=true
for provider_file in providers/*.yml; do
    if [ -f "$provider_file" ]; then
        if [ "$FIRST" = true ]; then
            # First file: copy as-is
            cat "$provider_file" > "$PROVIDERS_OUTPUT"
            FIRST=false
        else
            # Subsequent files: add separator and content
            echo "" >> "$PROVIDERS_OUTPUT"
            echo "---" >> "$PROVIDERS_OUTPUT"
            cat "$provider_file" >> "$PROVIDERS_OUTPUT"
        fi
    fi
done

if [ "$FIRST" = true ]; then
    echo "Warning: No provider files found!"
    touch "$PROVIDERS_OUTPUT"
else
    PROVIDER_COUNT=$(grep -c "^id:" "$PROVIDERS_OUTPUT" || echo "0")
    echo "✓ Created $PROVIDERS_OUTPUT with $PROVIDER_COUNT providers"
fi

echo ""
echo "✓ Consolidation complete!"
echo "  - $MODELS_OUTPUT"
echo "  - $PROVIDERS_OUTPUT"

