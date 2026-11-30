#!/bin/sh
set -eu

if [ "$(uname -s)-$(uname -m)" != "Darwin-arm64" ]; then
  echo "This launcher is for Apple Silicon. Use make up on other platforms." >&2
  exit 1
fi

project="$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)"
release="b12859"
runtime="$project/.runtime/llama-$release"
server="$runtime/llama-server"
if [ ! -x "$server" ]; then
  tmp="$(mktemp -d "$project/.runtime/.llama.XXXXXXXX")"
  trap 'rm -rf "$tmp"' EXIT
  trap 'exit 1' HUP INT TERM
  checksum="9b707737264d11dc6dac579734dc69549a893783a478f0e18f799dc79a4be6c4"
  curl --fail --location --retry 5 --retry-all-errors --output "$tmp/llama.tar.gz" \
    "https://github.com/ggml-org/llama.cpp/releases/download/$release/llama-$release-bin-macos-arm64.tar.gz"
  if [ "$(shasum -a 256 "$tmp/llama.tar.gz" | cut -d ' ' -f 1)" != "$checksum" ]; then
    echo "Error: llama.cpp release checksum does not match" >&2
    exit 1
  fi
  tar -xzf "$tmp/llama.tar.gz" -C "$tmp"
  mv "$tmp/llama-$release" "$runtime"
  rm -rf "$tmp"
  trap - EXIT HUP INT TERM
fi

exec "$server" --host 127.0.0.1 --port "${SEARCH_EMBEDDING_PORT:-11435}" \
  --model "$project/.runtime/models/qwen3-embedding-0.6b.gguf" \
  --alias qwen3-embedding:0.6b --embedding --pooling last \
  --ctx-size 16384 --batch-size 16384 --ubatch-size 16384 --parallel 1 \
  --device none --n-gpu-layers 0 --threads-batch 6 --no-warmup --log-verbosity 2
