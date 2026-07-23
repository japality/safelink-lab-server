#!/usr/bin/env bash
# SafeLink Lab server — one-line install on Ubuntu 22.04/24.04 VPS
#
# Usage:
#   curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/install.sh | sudo bash
#
# Options via env:
#   SAFELINK_REPO=https://github.com/japality/safelink-lab-server.git
#   SAFELINK_BRANCH=main
#   SAFELINK_LAB_MODE=healthy|captive|bad_tls   (default: healthy)
#   SAFELINK_LAB_PUBLIC_URL=http://YOUR_VPS:8080
#   SAFELINK_ALLOW_FROM=1.2.3.4                 (optional ufw restrict)
#   SAFELINK_SKIP_UFW=1
#
set -euo pipefail

REPO="${SAFELINK_REPO:-https://github.com/japality/safelink-lab-server.git}"
BRANCH="${SAFELINK_BRANCH:-main}"
INSTALL_BIN="${SAFELINK_BIN:-/usr/local/bin/safelink-lab}"
DATA_DIR="${SAFELINK_LAB_DATA_DIR:-/var/lib/safelink-lab}"
MODE="${SAFELINK_LAB_MODE:-healthy}"
PUBLIC_URL="${SAFELINK_LAB_PUBLIC_URL:-}"
ALLOW_FROM="${SAFELINK_ALLOW_FROM:-}"
SRC_DIR="${SAFELINK_SRC:-/tmp/safelink-lab-build-$$}"
SERVICE=safelink-lab

log() { echo "[safelink-lab install] $*"; }
die() { echo "[safelink-lab install] ERROR: $*" >&2; exit 1; }

if [[ "${EUID:-$(id -u)}" -ne 0 ]]; then
  die "Run as root: curl ... | sudo bash"
fi

export DEBIAN_FRONTEND=noninteractive

if ! command -v go >/dev/null 2>&1; then
  log "Installing golang..."
  apt-get update -y
  apt-get install -y golang-go git ca-certificates curl
fi

if ! command -v git >/dev/null 2>&1; then
  apt-get update -y
  apt-get install -y git ca-certificates curl
fi

log "Cloning ${REPO} (branch ${BRANCH})..."
rm -rf "$SRC_DIR"
git clone --depth 1 --branch "$BRANCH" "$REPO" "$SRC_DIR"

[[ -f "$SRC_DIR/main.go" ]] || die "main.go not found — check SAFELINK_REPO / SAFELINK_BRANCH"

log "Building safelink-lab..."
( cd "$SRC_DIR" && go build -trimpath -ldflags="-s -w" -o "$INSTALL_BIN" . )

chmod 755 "$INSTALL_BIN"
mkdir -p "$DATA_DIR"
chmod 755 "$DATA_DIR"

log "Setting initial mode: $MODE"
SAFELINK_LAB_DATA_DIR="$DATA_DIR" "$INSTALL_BIN" mode "$MODE"

UNIT="/etc/systemd/system/${SERVICE}.service"
cat > "$UNIT" <<EOF
[Unit]
Description=SafeLink Guardian Lab probe server
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
Environment=SAFELINK_LAB_DATA_DIR=${DATA_DIR}
EOF

if [[ -n "$PUBLIC_URL" ]]; then
  echo "Environment=SAFELINK_LAB_PUBLIC_URL=${PUBLIC_URL}" >> "$UNIT"
fi

cat >> "$UNIT" <<EOF
ExecStart=${INSTALL_BIN} serve -http :8080 -tls :8443
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable "$SERVICE"
systemctl restart "$SERVICE"

if [[ "${SAFELINK_SKIP_UFW:-}" != "1" ]] && command -v ufw >/dev/null 2>&1; then
  if [[ -n "$ALLOW_FROM" ]]; then
    log "ufw: allow 8080,8443 from $ALLOW_FROM"
    ufw allow from "$ALLOW_FROM" to any port 8080 proto tcp comment 'safelink-lab' || true
    ufw allow from "$ALLOW_FROM" to any port 8443 proto tcp comment 'safelink-lab-tls' || true
  else
    log "ufw: allow 8080,8443 (consider SAFELINK_ALLOW_FROM=你的IP)"
    ufw allow 8080/tcp comment 'safelink-lab' || true
    ufw allow 8443/tcp comment 'safelink-lab-tls' || true
  fi
fi

rm -rf "$SRC_DIR"

IP_HINT="$(curl -fsS --max-time 4 https://api.ipify.org 2>/dev/null || hostname -I 2>/dev/null | awk '{print $1}' || echo 'YOUR_VPS_IP')"

log ""
log "══════════════════════════════════════════════════════"
log " SafeLink Lab server installed"
log "══════════════════════════════════════════════════════"
log " Binary:   $INSTALL_BIN"
log " Service:  systemctl status $SERVICE"
log " Mode:     $(SAFELINK_LAB_DATA_DIR="$DATA_DIR" "$INSTALL_BIN" status 2>/dev/null | grep ^mode= || echo mode=$MODE)"
log ""
log " App 設定 → Lab 探測 URL:"
log "   http://${IP_HINT}:8080"
log "   或 HTTPS: SAFELINK_DOMAIN=你的域名 bash scripts/setup-nginx-https.sh"
log "   然後 App 填 https://你的域名"
log ""
log " Switch modes:"
log "   safelink-lab mode healthy | captive | bad_tls"
log ""
log " Stop / remove:"
log "   curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/uninstall.sh | sudo bash"
log "══════════════════════════════════════════════════════"
