#!/usr/bin/env bash
set -euo pipefail

REPO="arnavsurve/treegrep"
INSTALL_DIR="${INSTALL_DIR:-/usr/local/bin}"

detect_platform() {
  local os arch

  case "$(uname -s)" in
    Linux)  os="linux" ;;
    Darwin) os="darwin" ;;
    *)      echo "Unsupported OS: $(uname -s)" >&2; exit 1 ;;
  esac

  case "$(uname -m)" in
    x86_64|amd64)  arch="amd64" ;;
    arm64|aarch64) arch="arm64" ;;
    *)             echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
  esac

  echo "${os}_${arch}"
}

get_latest_version() {
  curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" \
    | grep '"tag_name"' \
    | head -1 \
    | sed -E 's/.*"tag_name": *"([^"]+)".*/\1/'
}

main() {
  local platform version url tmpdir

  platform="$(detect_platform)"
  version="${VERSION:-$(get_latest_version)}"

  if [ -z "$version" ]; then
    echo "Error: could not determine latest version. Set VERSION= explicitly or check https://github.com/${REPO}/releases" >&2
    exit 1
  fi

  url="https://github.com/${REPO}/releases/download/${version}/treegrep_${platform}.tar.gz"

  echo "Installing treegrep ${version} (${platform})..."

  tmpdir="$(mktemp -d)"
  trap 'rm -rf "$tmpdir"' EXIT

  curl -fsSL "$url" -o "${tmpdir}/treegrep.tar.gz"
  tar -xzf "${tmpdir}/treegrep.tar.gz" -C "$tmpdir"

  if [ -w "$INSTALL_DIR" ]; then
    install "${tmpdir}/treegrep" "$INSTALL_DIR/treegrep"
  else
    echo "Writing to ${INSTALL_DIR} requires sudo."
    sudo install "${tmpdir}/treegrep" "$INSTALL_DIR/treegrep"
  fi

  echo "Installed treegrep to ${INSTALL_DIR}/treegrep"
}

main
