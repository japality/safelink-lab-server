# Handoff — Cloud Agent

**Repo:** `japality/safelink-lab-server`  
**Owner:** Japality Limited  
**License:** MIT  

## Your job on VPS

1. `curl | sudo bash` install script (see README)
2. Open firewall **8080/tcp**, **8443/tcp** (restrict source IP if possible)
3. Tell user App Lab URL: `http://<VPS_IP>:8080`
4. Cycle modes for App testing:
   - `safelink-lab mode healthy` → Portal should **not** alert
   - `safelink-lab mode captive` → Portal **suspected**
   - `safelink-lab mode bad_tls` → TLS **anomaly** (:8443 self-signed)

## Shutdown old / wrong host

If a previous shared lab IP is still active, **do not** point App there. Deploy this repo on **user-owned VPS** only.

```bash
# On user VPS when done:
curl -fsSL https://raw.githubusercontent.com/japality/safelink-lab-server/main/scripts/uninstall.sh | sudo bash
```

## Build from source

```bash
go build -trimpath -ldflags="-s -w" -o safelink-lab .
```

No external Go modules. Go 1.22+.

## systemd

After install: `systemctl status safelink-lab` · logs: `journalctl -u safelink-lab -f`

Mode changes apply immediately (reads `/var/lib/safelink-lab/mode` per request).
