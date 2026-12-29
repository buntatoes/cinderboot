#!/bin/sh
# SPDX-License-Identifier: LGPL-2.1-only
# Copyright (c) 2026 buntatoes
#
# Install Cinderboot on Linux into /opt/cinderboot (or $HOME/.local/opt/cinderboot with --user)
# and register its desktop launcher and Polkit policy.
#
# Remote usage:
#   curl -fsSL https://raw.githubusercontent.com/buntatoes/cinderboot/main/scripts/install.sh | sh
# Local checkout usage:
#   ./scripts/install.sh --local [--user] [--prefix DIR]

set -eu

REPO="${CINDERBOOT_REPO:-buntatoes/cinderboot}"
VERSION="${CINDERBOOT_VERSION:-latest}"

PREFIX="/opt/cinderboot"
BIN_LINK_DIR="/usr/local/bin"
USER_MODE=0
LOCAL_MODE=0
PREFIX_SET=0

while [ $# -gt 0 ]; do
  case "$1" in
    --user)
      USER_MODE=1
      if [ "$PREFIX_SET" -eq 0 ]; then
        PREFIX="$HOME/.local/opt/cinderboot"
      fi
      BIN_LINK_DIR="$HOME/.local/bin"
      ;;
    --prefix)
      shift
      PREFIX="$1"
      PREFIX_SET=1
      ;;
    --prefix=*)
      PREFIX="${1#--prefix=}"
      PREFIX_SET=1
      ;;
    --local)
      LOCAL_MODE=1
      ;;
    -h|--help)
      echo "Usage: install.sh [--user] [--prefix DIR] [--local]"
      exit 0
      ;;
    *)
      echo "cinderboot install: unknown option '$1'" >&2
      exit 1
      ;;
  esac
  shift
done

OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
if [ "$OS" != "linux" ]; then
  echo "cinderboot install: this installer targets Linux (Windows users: use scripts/install.ps1)." >&2
  exit 1
fi

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64|amd64) ARCH="x86_64" ;;
  *)
    echo "cinderboot install: unsupported Linux architecture '$ARCH' (x86_64 supported)." >&2
    exit 1
    ;;
esac

SUDO=""
if [ "$USER_MODE" -eq 0 ] && [ "$(id -u)" -ne 0 ]; then
  if command -v sudo >/dev/null 2>&1; then
    SUDO="sudo"
  elif command -v doas >/dev/null 2>&1; then
    SUDO="doas"
  else
    echo "cinderboot install: /opt requires root or sudo; falling back to $HOME/.local/opt/cinderboot"
    USER_MODE=1
    PREFIX="$HOME/.local/opt/cinderboot"
    BIN_LINK_DIR="$HOME/.local/bin"
  fi
fi

run_priv() {
  if [ -n "$SUDO" ]; then
    $SUDO "$@"
  else
    "$@"
  fi
}

TMP_DIR="$(mktemp -d)"
cleanup() {
  rm -rf "$TMP_DIR"
}
trap cleanup EXIT

SRC_BIN=""
SRC_SVG=""
SRC_PNG=""
SRC_POLICY=""

if [ "$LOCAL_MODE" -eq 1 ]; then
  SCRIPT_DIR="$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
  ROOT_DIR="$(dirname -- "$SCRIPT_DIR")"
  if [ ! -x "$ROOT_DIR/dist/cinderboot" ]; then
    make -C "$ROOT_DIR" build-linux
  fi
  SRC_BIN="$ROOT_DIR/dist/cinderboot"
  SRC_SVG="$ROOT_DIR/assets/icon.svg"
  SRC_PNG="$ROOT_DIR/assets/icon.png"
  SRC_POLICY="$ROOT_DIR/packaging/linux/com.buntatoes.cinderboot.policy"
else
  ASSET="cinderboot-linux-${ARCH}.tar.gz"
  if [ "$VERSION" = "latest" ]; then
    DL_URL="https://github.com/${REPO}/releases/latest/download/${ASSET}"
  else
    DL_URL="https://github.com/${REPO}/releases/download/${VERSION}/${ASSET}"
  fi

  echo "Downloading ${DL_URL}..."
  if curl -fsSL "$DL_URL" -o "$TMP_DIR/${ASSET}" 2>/dev/null; then
    tar -xzf "$TMP_DIR/${ASSET}" -C "$TMP_DIR"
    SRC_BIN="$(find "$TMP_DIR" -maxdepth 3 -type f -name cinderboot | head -n 1)"
    SRC_SVG="$(find "$TMP_DIR" -maxdepth 3 -type f -name icon.svg | head -n 1 || true)"
    SRC_PNG="$(find "$TMP_DIR" -maxdepth 3 -type f -name icon.png | head -n 1 || true)"
    SRC_POLICY="$(find "$TMP_DIR" -maxdepth 3 -type f -name com.buntatoes.cinderboot.policy | head -n 1 || true)"
  elif command -v hlc >/dev/null 2>&1 && command -v git >/dev/null 2>&1; then
    echo "Release archive not found; building cinderboot from source with hlc..."
    git clone --depth 1 "https://github.com/${REPO}.git" "$TMP_DIR/cinderboot"
    make -C "$TMP_DIR/cinderboot" build-linux
    SRC_BIN="$TMP_DIR/cinderboot/dist/cinderboot"
    SRC_SVG="$TMP_DIR/cinderboot/assets/icon.svg"
    SRC_PNG="$TMP_DIR/cinderboot/assets/icon.png"
    SRC_POLICY="$TMP_DIR/cinderboot/packaging/linux/com.buntatoes.cinderboot.policy"
  else
    echo "cinderboot install: failed to download release archive and hlc is not installed." >&2
    exit 1
  fi
fi

if [ -z "$SRC_BIN" ] || [ ! -f "$SRC_BIN" ]; then
  echo "cinderboot install: compiled cinderboot binary not found." >&2
  exit 1
fi

run_priv mkdir -p "$PREFIX/bin" "$BIN_LINK_DIR"
run_priv cp "$SRC_BIN" "$PREFIX/bin/cinderboot"
run_priv chmod 755 "$PREFIX/bin/cinderboot"
run_priv ln -sf "$PREFIX/bin/cinderboot" "$BIN_LINK_DIR/cinderboot"

USER_APPS_DIR="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
USER_ICONS_SVG="${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/scalable/apps"
USER_ICONS_PNG="${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor/256x256/apps"
mkdir -p "$USER_APPS_DIR" "$USER_ICONS_SVG" "$USER_ICONS_PNG"

if [ -n "$SRC_SVG" ] && [ -f "$SRC_SVG" ]; then
  cp "$SRC_SVG" "$USER_ICONS_SVG/cinderboot.svg"
  if [ "$USER_MODE" -eq 0 ]; then
    run_priv mkdir -p /usr/share/icons/hicolor/scalable/apps
    run_priv cp "$SRC_SVG" /usr/share/icons/hicolor/scalable/apps/cinderboot.svg
  fi
fi
if [ -n "$SRC_PNG" ] && [ -f "$SRC_PNG" ]; then
  cp "$SRC_PNG" "$USER_ICONS_PNG/cinderboot.png"
  if [ "$USER_MODE" -eq 0 ]; then
    run_priv mkdir -p /usr/share/icons/hicolor/256x256/apps
    run_priv cp "$SRC_PNG" /usr/share/icons/hicolor/256x256/apps/cinderboot.png
  fi
fi

DESKTOP_CONTENT="[Desktop Entry]
Type=Application
Name=Cinderboot
GenericName=Bootable USB Creator
Comment=Fast native bootable USB creator written in H
TryExec=${PREFIX}/bin/cinderboot
Exec=${PREFIX}/bin/cinderboot
Icon=cinderboot
Terminal=false
Categories=System;Utility;
Keywords=usb;iso;flash;bootable;linux;windows;
StartupWMClass=cinderboot
"

printf '%s' "$DESKTOP_CONTENT" > "$USER_APPS_DIR/cinderboot.desktop"
if [ "$USER_MODE" -eq 0 ] && [ -d /usr/share/applications ]; then
  printf '%s' "$DESKTOP_CONTENT" > "$TMP_DIR/cinderboot.desktop"
  run_priv cp "$TMP_DIR/cinderboot.desktop" /usr/share/applications/cinderboot.desktop
fi

if [ "$USER_MODE" -eq 0 ] && [ -n "$SRC_POLICY" ] && [ -f "$SRC_POLICY" ] && [ -d /usr/share/polkit-1/actions ]; then
  run_priv cp "$SRC_POLICY" /usr/share/polkit-1/actions/com.buntatoes.cinderboot.policy
fi

if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database "$USER_APPS_DIR" >/dev/null 2>&1 || true
fi
if command -v gtk-update-icon-cache >/dev/null 2>&1; then
  gtk-update-icon-cache -f -t "${XDG_DATA_HOME:-$HOME/.local/share}/icons/hicolor" >/dev/null 2>&1 || true
fi

echo "Installed cinderboot to $PREFIX/bin/cinderboot (linked at $BIN_LINK_DIR/cinderboot)"
echo "Desktop launcher registered at $USER_APPS_DIR/cinderboot.desktop"
