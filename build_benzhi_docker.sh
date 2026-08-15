#!/usr/bin/env sh
set -eu

image_name="${1:-shift-window-cli-20260815:benzhi}"

for platform in linux/amd64 linux/arm64; do
  docker buildx build --platform "$platform" --load -t "$image_name" -f benzhi.Dockerfile .
  docker run --rm --platform "$platform" --entrypoint go "$image_name" build ./...
  docker run --rm --platform "$platform" "$image_name"
done
