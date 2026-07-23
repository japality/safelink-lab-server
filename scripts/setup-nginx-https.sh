#!/usr/bin/env bash
# Reverse-proxy https://YOUR_DOMAIN → safelink-lab :8080 (Let's Encrypt).
#
# Usage (on VPS, as root):
#   SAFELINK_DOMAIN=japality.top \
#   SAFELINK_LAB_PUBLIC_URL=https://japality.top \
#   bash scripts/setup-nginx-https.sh
#
# Requires: safelink-lab already running on 127.0.0.1:8080, DNS A record → this VPS.
#
set -euo pipefail

DOMAIN="${SAFELINK_DOMAIN:-}"
PUBLIC_URL="${SAFELINK_LAB_PUBLIC_URL:-}"
EMAIL="${SAFELINK_LE_EMAIL:-}"
UPSTREAM="${SAFELINK_LAB_UPSTREAM:-http://127.0.0.1:8080}"
SITE="/etc/nginx/sites-available/safelink-lab"

log() { echo "[safelink-lab nginx] $*"; }
die() { echo "[safelink-lab nginx] ERROR: $*" >&2; exit 1; }

[[ "${EUID:-$(id -u)}" -ne 0 ]] && die "Run as root"
[[ -n "$DOMAIN" ]] || die "Set SAFELINK_DOMAIN=japality.top"
[[ -n "$EMAIL" ]] || EMAIL="admin@${DOMAIN}"

export DEBIAN_FRONTEND=noninteractive
apt-get update -y
apt-get install -y nginx certbot python3-certbot-nginx

cat > "$SITE" <<EOF
server {
    listen 80;
    listen [::]:80;
    server_name ${DOMAIN};

    location / {
        proxy_pass ${UPSTREAM};
        proxy_http_version 1.1;
        proxy_set_header Host \$host;
        proxy_set_header X-Real-IP \$remote_addr;
        proxy_set_header X-Forwarded-For \$proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto \$scheme;
        proxy_set_header X-Forwarded-Host \$host;
    }
}
EOF

ln -sf "$SITE" /etc/nginx/sites-enabled/safelink-lab
nginx -t
systemctl reload nginx

certbot --nginx -d "$DOMAIN" --non-interactive --agree-tos -m "$EMAIL" --redirect

if command -v ufw >/dev/null 2>&1; then
  ufw allow 'Nginx Full' comment 'safelink-lab-https' || true
fi

if [[ -n "$PUBLIC_URL" ]] && command -v safelink-lab >/dev/null 2>&1; then
  UNIT="/etc/systemd/system/safelink-lab.service"
  if [[ -f "$UNIT" ]] && ! grep -q "SAFELINK_LAB_PUBLIC_URL=${PUBLIC_URL}" "$UNIT"; then
    if grep -q SAFELINK_LAB_PUBLIC_URL "$UNIT"; then
      sed -i "s|Environment=SAFELINK_LAB_PUBLIC_URL=.*|Environment=SAFELINK_LAB_PUBLIC_URL=${PUBLIC_URL}|" "$UNIT"
    else
      sed -i "/Environment=SAFELINK_LAB_DATA_DIR/a Environment=SAFELINK_LAB_PUBLIC_URL=${PUBLIC_URL}" "$UNIT"
    fi
    systemctl daemon-reload
    systemctl restart safelink-lab
  fi
fi

log ""
log "HTTPS Lab ready:"
log "  App Lab URL → https://${DOMAIN}"
log "  Probe:       curl -sI https://${DOMAIN}/probe/https   # expect 204 in healthy"
log "  Status:      curl -s  https://${DOMAIN}/lab/status"
log ""
