#!/usr/bin/env bash
# Stop and disable SafeLink Lab server on VPS
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/uninstall.sh | sudo bash
#
set -euo pipefail

SERVICE=safelink-lab
INSTALL_BIN="${SAFELINK_BIN:-/usr/local/bin/safelink-lab}"
DATA_DIR="${SAFELINK_LAB_DATA_DIR:-/var/lib/safelink-lab}"
REMOVE_DATA="${SAFELINK_REMOVE_DATA:-0}"

log() { echo "[safelink-lab uninstall] $*"; }

if [[ "${EUID:-$(id -u)}" -ne 0 ]]; then
  echo "Run as root: curl ... | sudo bash" >&2
  exit 1
fi

if systemctl is-enabled "$SERVICE" >/dev/null 2>&1; then
  log "Stopping $SERVICE..."
  systemctl stop "$SERVICE"
  systemctl disable "$SERVICE"
fi

if [[ -f "/etc/systemd/system/${SERVICE}.service" ]]; then
  rm -f "/etc/systemd/system/${SERVICE}.service"
  systemctl daemon-reload
  log "Removed systemd unit"
fi

if [[ -f "$INSTALL_BIN" ]]; then
  rm -f "$INSTALL_BIN"
  log "Removed $INSTALL_BIN"
fi

if [[ "$REMOVE_DATA" == "1" && -d "$DATA_DIR" ]]; then
  rm -rf "$DATA_DIR"
  log "Removed data dir $DATA_DIR"
else
  log "Data kept at $DATA_DIR (set SAFELINK_REMOVE_DATA=1 to delete)"
fi

log "Done. Verify: curl http://YOUR_VPS:8080/lab/status (should fail)"
