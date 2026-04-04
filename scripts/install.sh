#!/bin/sh

set -eu

REPO="Ramyprojs/pomodoro-go"
BINARY_NAME="pomo"

detect_os() {
  case "$(uname -s)" in
    Linux) printf '%s' "linux" ;;
    Darwin) printf '%s' "darwin" ;;
    *)
      printf 'Unsupported operating system: %s\n' "$(uname -s)" >&2
      exit 1
      ;;
  esac
}

detect_arch() {
  case "$(uname -m)" in
    x86_64|amd64) printf '%s' "amd64" ;;
    arm64|aarch64) printf '%s' "arm64" ;;
    *)
      printf 'Unsupported architecture: %s\n' "$(uname -m)" >&2
      exit 1
      ;;
  esac
}

download() {
  url="$1"
  output="$2"

  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$output"
    return
  fi

  if command -v wget >/dev/null 2>&1; then
    wget -qO "$output" "$url"
    return
  fi

  printf 'curl or wget is required to install %s\n' "$BINARY_NAME" >&2
  exit 1
}

OS="$(detect_os)"
ARCH="$(detect_arch)"
ASSET_NAME="${BINARY_NAME}-${OS}-${ARCH}"
DOWNLOAD_URL="https://github.com/${REPO}/releases/latest/download/${ASSET_NAME}"
TMP_DIR="$(mktemp -d)"
TMP_BIN="${TMP_DIR}/${BINARY_NAME}"
INSTALL_DIR="/usr/local/bin"

cleanup() {
  rm -rf "$TMP_DIR"
}

trap cleanup EXIT INT TERM

printf 'Downloading %s from %s\n' "$BINARY_NAME" "$DOWNLOAD_URL"
download "$DOWNLOAD_URL" "$TMP_BIN"
chmod +x "$TMP_BIN"

if [ -w "$INSTALL_DIR" ]; then
  mv "$TMP_BIN" "${INSTALL_DIR}/${BINARY_NAME}"
  printf '✓ %s installed! Run: %s start\n' "$BINARY_NAME" "$BINARY_NAME"
  exit 0
fi

if command -v sudo >/dev/null 2>&1; then
  sudo mv "$TMP_BIN" "${INSTALL_DIR}/${BINARY_NAME}"
  printf '✓ %s installed! Run: %s start\n' "$BINARY_NAME" "$BINARY_NAME"
  exit 0
fi

INSTALL_DIR="${HOME}/bin"
mkdir -p "$INSTALL_DIR"
mv "$TMP_BIN" "${INSTALL_DIR}/${BINARY_NAME}"

printf 'Installed %s to %s\n' "$BINARY_NAME" "$INSTALL_DIR"
printf 'Add %s to your PATH if needed, then run: %s start\n' "$INSTALL_DIR" "$BINARY_NAME"
