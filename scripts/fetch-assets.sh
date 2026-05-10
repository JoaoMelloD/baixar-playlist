#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TMP_DIR="$(mktemp -d)"
trap 'rm -rf "$TMP_DIR"' EXIT

mkdir -p "$ROOT_DIR/internal/app/assets/linux-amd64"
mkdir -p "$ROOT_DIR/internal/app/assets/windows-amd64"

echo "Downloading yt-dlp linux-amd64..."
curl -L --fail --retry 3 \
  -o "$ROOT_DIR/internal/app/assets/linux-amd64/yt-dlp" \
  "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp_linux"
chmod 0755 "$ROOT_DIR/internal/app/assets/linux-amd64/yt-dlp"

echo "Downloading yt-dlp windows-amd64..."
curl -L --fail --retry 3 \
  -o "$ROOT_DIR/internal/app/assets/windows-amd64/yt-dlp.exe" \
  "https://github.com/yt-dlp/yt-dlp/releases/latest/download/yt-dlp.exe"

echo "Downloading ffmpeg linux-amd64..."
curl -L --fail --retry 3 \
  -o "$TMP_DIR/ffmpeg-linux.tar.xz" \
  "https://johnvansickle.com/ffmpeg/builds/ffmpeg-git-amd64-static.tar.xz"
tar -xJf "$TMP_DIR/ffmpeg-linux.tar.xz" -C "$TMP_DIR"
cp "$(find "$TMP_DIR" -path '*/ffmpeg' -type f | head -n 1)" "$ROOT_DIR/internal/app/assets/linux-amd64/ffmpeg"
chmod 0755 "$ROOT_DIR/internal/app/assets/linux-amd64/ffmpeg"

echo "Downloading ffmpeg windows-amd64..."
curl -L --fail --retry 3 \
  -o "$TMP_DIR/ffmpeg-windows.zip" \
  "https://www.gyan.dev/ffmpeg/builds/ffmpeg-release-essentials.zip"
unzip -q "$TMP_DIR/ffmpeg-windows.zip" -d "$TMP_DIR/ffmpeg-windows"
cp "$(find "$TMP_DIR/ffmpeg-windows" -path '*/bin/ffmpeg.exe' -type f | head -n 1)" "$ROOT_DIR/internal/app/assets/windows-amd64/ffmpeg.exe"

echo "Assets updated."
