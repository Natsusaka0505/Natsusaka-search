#!/bin/sh
set -eu

model_dir="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)/.runtime/models"
model="$model_dir/qwen3-embedding-0.6b.gguf"
digest="06507c7b42688469c4e7298b0a1e16deff06caf291cf0a5b278c308249c3e439"
registry="https://registry.ollama.ai/v2/library/qwen3-embedding/blobs"

checksum() {
  if command -v sha256sum >/dev/null 2>&1; then
    sha256sum "$1" | cut -d ' ' -f 1
  else
    shasum -a 256 "$1" | cut -d ' ' -f 1
  fi
}

mkdir -p "$model_dir"
if [ -f "$model" ] && [ "$(checksum "$model")" = "$digest" ]; then
  echo "Qwen3 embedding model ready"
  exit 0
fi

file="$(mktemp "$model_dir/.qwen3-embedding.XXXXXXXX")"
trap 'rm -f "$file"' EXIT
trap 'exit 1' HUP INT TERM
attempt=1
until curl --fail --location --connect-timeout 20 --continue-at - --output "$file" "$registry/sha256:$digest"; do
  if [ -s "$file" ] && [ "$(checksum "$file")" = "$digest" ]; then
    break
  fi
  if [ "$attempt" -ge 5 ]; then
    echo "Error: could not finish downloading the embedding model" >&2
    exit 1
  fi
  attempt=$((attempt + 1))
  sleep 2
done
if [ "$(checksum "$file")" != "$digest" ]; then
  echo "Error: embedding model checksum does not match" >&2
  exit 1
fi
chmod 644 "$file"
mv -f "$file" "$model"
echo "Qwen3 embedding model ready"
