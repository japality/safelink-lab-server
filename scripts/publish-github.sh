#!/usr/bin/env bash
# Create GitHub repo and push safelink-lab-server (run once after gh auth login)
#
# Usage:
#   gh auth login
#   bash scripts/publish-github.sh
#   bash scripts/publish-github.sh --public   # default
#   bash scripts/publish-github.sh --private
#
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

VIS="--public"
[[ "${1:-}" == "--private" ]] && VIS="--private"

OWNER="${GITHUB_OWNER:-japality}"
REPO_NAME="${GITHUB_REPO:-safelink-lab-server}"

if ! command -v gh >/dev/null 2>&1; then
  echo "Install GitHub CLI: sudo apt install gh && gh auth login" >&2
  exit 1
fi

if ! gh auth status >/dev/null 2>&1; then
  echo "Run: gh auth login" >&2
  exit 1
fi

if [[ ! -d .git ]]; then
  git init -b main
  git add .
  git commit -m "$(cat <<'EOF'
Initial release: SafeLink Lab probe server (Go).

Single binary HTTP :8080 + self-signed TLS :8443 for App validation.
EOF
)"
fi

if gh repo view "${OWNER}/${REPO_NAME}" >/dev/null 2>&1; then
  echo "Repo exists: https://github.com/${OWNER}/${REPO_NAME}"
  git remote remove origin 2>/dev/null || true
  git remote add origin "https://github.com/${OWNER}/${REPO_NAME}.git"
  git push -u origin main
else
  gh repo create "${REPO_NAME}" ${VIS} --source=. --remote=origin --push \
    --description "SafeLink Guardian Lab probe server — Go single binary (HTTP + self-signed TLS)"
fi

echo ""
echo "✅ Published: https://github.com/${OWNER}/${REPO_NAME}"
echo ""
echo "VPS install:"
echo "  curl -fsSL https://raw.githubusercontent.com/${OWNER}/${REPO_NAME}/main/scripts/install.sh | sudo bash"
echo ""
echo "VPS uninstall:"
echo "  curl -fsSL https://raw.githubusercontent.com/${OWNER}/${REPO_NAME}/main/scripts/uninstall.sh | sudo bash"
