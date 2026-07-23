# safelink-lab-server

**SafeLink Guardian Lab probe server** — single Go binary for defensive WiFi validation.

| | |
|---|---|
| **Copyright** | © 2026 [Japality Limited](https://github.com/japality) |
| **License** | [MIT](LICENSE) |
| **Companion app** | [SafeLink Guardian](https://github.com/japality/safelink-guardian) |

> Deploy only on **VPS you own**. Used to verify App captive-portal / TLS probes — **not** for unauthorized networks.

---

## Cloud agent quick start

```bash
git clone https://github.com/japality/safelink-lab-server.git
cd safelink-lab-server
go build -o safelink-lab .
go test ./...   # no tests yet — build is the smoke check

# VPS one-liner (Ubuntu 22.04/24.04, as root):
curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/install.sh | sudo bash

# Stop / remove on VPS:
curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/uninstall.sh | sudo bash
```

**App setting → Lab URL:** `https://YOUR_DOMAIN` (recommended) or `http://YOUR_VPS:8080`

**HTTPS (port 443):** after install, run `scripts/setup-nginx-https.sh` with Let's Encrypt — see below.

**Modes:** `safelink-lab mode healthy|captive|bad_tls`

---

## What this repo is

Pure **Golang** (stdlib only). One process serves:

| Port | Protocol | Purpose |
|------|----------|---------|
| `:8080` | HTTP | Main Lab endpoints (App uses this URL) |
| `:8443` | HTTPS (self-signed) | `bad_tls` mode — TLS anomaly probe |

### Endpoints

| Path | Description |
|------|-------------|
| `GET /generate_204` | Android captive check (204 or 302) |
| `GET /probe/https` | App HTTPS reachability (204 or 302) — user-owned probe only |
| `GET /lab/status` | Mode JSON for regression scripts |
| `GET /api/captive-portal` | RFC 8908 Capport API |
| `GET /portal` | Fake login page (captive redirect target) |

Static pages are embedded via `//go:embed static/*`.

---

## Install on VPS

```bash
curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/install.sh | sudo bash
```

Options (env):

```bash
sudo SAFELINK_LAB_MODE=healthy \
     SAFELINK_ALLOW_FROM=YOUR_PUBLIC_IP \
     SAFELINK_LAB_PUBLIC_URL=http://YOUR_VPS:8080 \
     bash -c "$(curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/install.sh)"
```

Installs `/usr/local/bin/safelink-lab`, systemd unit `safelink-lab`, data in `/var/lib/safelink-lab`.

### HTTPS on your domain (e.g. `https://japality.top`)

Point DNS A record to your VPS, then:

```bash
sudo SAFELINK_DOMAIN=japality.top \
     SAFELINK_LAB_PUBLIC_URL=https://japality.top \
     SAFELINK_LE_EMAIL=you@example.com \
     bash -c "$(curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/setup-nginx-https.sh)"
```

App **Lab URL** → `https://japality.top` (no `:8080`). Nginx proxies to `:8080`; Let's Encrypt provides the TLS cert.

---

## Uninstall / stop

```bash
curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/uninstall.sh | sudo bash

# Also delete certs + mode file:
sudo SAFELINK_REMOVE_DATA=1 bash -c "$(curl -fsSL .../uninstall.sh)"
```

Or SSH:

```bash
sudo systemctl stop safelink-lab
sudo systemctl disable safelink-lab
```

---

## Local development

```bash
go build -o safelink-lab .
./safelink-lab serve -data /tmp/sl-data -mode captive
curl -s -o /dev/null -w '%{http_code}\n' http://127.0.0.1:8080/generate_204   # 302
./safelink-lab mode healthy
curl -s http://127.0.0.1:8080/lab/status
```

---

## Repository layout

```
├── main.go                 # HTTP + TLS servers, mode switching
├── static/                 # index.html, portal.html (embedded)
├── scripts/
│   ├── install.sh          # VPS install
│   ├── uninstall.sh        # VPS remove
│   └── publish-github.sh   # Maintainer publish helper
├── systemd/safelink-lab.service
├── LICENSE                 # MIT — Japality Limited
└── README.md
```

---

## Regression (from SafeLink Guardian repo)

```bash
SAFELINK_LAB_URL=http://YOUR_VPS:8080 bash scripts/lab_regression.sh
```

---

## Legal

MIT licensed. Intended for **defensive validation** on infrastructure you control. Japality Limited provides no warranty. Do not use to intercept third-party traffic without authorization.
