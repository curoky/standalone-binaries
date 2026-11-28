#!/usr/bin/env bash
set -euo pipefail

if [[ "${GITHUB_ACTIONS:-}" != true || "${RUNNER_OS:-}" != Linux ]]; then
  echo "Disk cleanup is only supported on Linux GitHub Actions runners." >&2
  exit 1
fi

df -h

# Nix supplies build tools. Remove only unused preinstalled SDKs, not system
# packages or runner/action caches: Actions' Node runtime lives in runner-cache.
sudo rm -rf -- \
  /opt/hostedtoolcache \
  /opt/pipx \
  /usr/local/lib/android \
  /usr/local/.ghcup \
  /usr/local/share/chromium \
  /usr/local/share/powershell \
  /usr/local/share/vcpkg \
  /usr/local/aws-cli \
  /usr/local/aws-sam-cli \
  /usr/share/dotnet \
  /usr/share/swift \
  /usr/share/miniconda \
  /usr/share/sbt \
  /usr/share/kotlinc \
  /usr/lib/jvm \
  /usr/lib/google-cloud-sdk \
  /usr/lib/firefox

df -h
free
