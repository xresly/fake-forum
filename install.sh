#!/usr/bin/env bash
# fake-forum one-click installer
# Usage:  bash install.sh
# Non-interactive overrides (env): PRESET=1..4 INSTALL_DIR=/opt/fake-forum PORT=8081
#   BIND=127.0.0.1 SITE_NAME="My Forum" ACCENT="#b08d57" VERSION=v1.0.0
set -euo pipefail

REPO="xresly/fake-forum"
VERSION="${VERSION:-latest}"

# ---------- presets: lang|site name|accent ----------
PRESETS=(
  "zh|会员论坛|#a63d40"
  "zh-TW|會員論壇|#2e6f8e"
  "en|Members Forum|#b08d57"
  "ja|メンバーズフォーラム|#5b7553"
)
PRESET_LABELS=(
  "简体中文 (Simplified Chinese)"
  "繁體中文 (Traditional Chinese)"
  "English"
  "日本語 (Japanese)"
)

if [ "$(id -u)" -ne 0 ]; then
  echo "Please run as root (sudo bash install.sh)." >&2; exit 1
fi
command -v systemctl >/dev/null || { echo "systemd is required." >&2; exit 1; }

ask() { # ask VAR "prompt" "default"
  local var="$1" prompt="$2" def="$3" val="${!1:-}"
  if [ -z "$val" ]; then
    if [ -t 0 ]; then
      read -r -p "$prompt [$def]: " val || true
    fi
    val="${val:-$def}"
  fi
  printf -v "$var" '%s' "$val"
}

echo "=== fake-forum installer ==="
echo "Choose a preset:"
for i in "${!PRESETS[@]}"; do
  echo "  $((i+1))) ${PRESET_LABELS[$i]}"
done
ask PRESET "Preset number" "1"
case "$PRESET" in 1|2|3|4) ;; *) echo "Invalid preset: $PRESET" >&2; exit 1;; esac
IFS='|' read -r LANG_CODE DEF_NAME DEF_ACCENT <<< "${PRESETS[$((PRESET-1))]}"

ask SITE_NAME "Site name" "$DEF_NAME"
ask ACCENT "Accent colour (CSS hex)" "$DEF_ACCENT"
ask INSTALL_DIR "Install directory" "/opt/fake-forum"
ask PORT "Listen port" "8081"
ask BIND "Bind address (127.0.0.1 = local/reverse-proxy only, 0.0.0.0 = public)" "127.0.0.1"

case "$(uname -m)" in
  x86_64|amd64) ARCH=amd64 ;;
  aarch64|arm64) ARCH=arm64 ;;
  *) echo "Unsupported architecture: $(uname -m)" >&2; exit 1 ;;
esac

if [ "$VERSION" = "latest" ]; then
  URL="https://github.com/$REPO/releases/latest/download/fakeforum-linux-$ARCH"
else
  URL="https://github.com/$REPO/releases/download/$VERSION/fakeforum-linux-$ARCH"
fi

echo "Downloading $URL ..."
mkdir -p "$INSTALL_DIR"
TMP="$(mktemp)"
trap 'rm -f "$TMP"' EXIT
if command -v curl >/dev/null; then
  curl -fL --retry 3 -o "$TMP" "$URL"
elif command -v wget >/dev/null; then
  wget -O "$TMP" "$URL"
else
  echo "curl or wget is required." >&2; exit 1
fi
install -m 0755 "$TMP" "$INSTALL_DIR/fakeforum"

cat > /etc/systemd/system/fake-forum.service <<EOF
[Unit]
Description=fake-forum ($SITE_NAME)
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
ExecStart=$INSTALL_DIR/fakeforum -addr $BIND:$PORT -name "$SITE_NAME" -lang $LANG_CODE -accent "$ACCENT"
WorkingDirectory=$INSTALL_DIR
Restart=on-failure
RestartSec=3
NoNewPrivileges=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now fake-forum
sleep 1
if systemctl is-active --quiet fake-forum; then
  echo
  echo "Done. fake-forum is running:"
  echo "  Site name : $SITE_NAME ($LANG_CODE)"
  echo "  Listen    : $BIND:$PORT"
  echo "  Binary    : $INSTALL_DIR/fakeforum"
  echo "  Service   : systemctl status fake-forum"
  if [ "$BIND" = "127.0.0.1" ]; then
    echo "  Note      : bound to localhost; put a reverse proxy (nginx/Caddy) in front for public access."
  fi
else
  echo "Service failed to start. Check: journalctl -u fake-forum -n 50" >&2
  exit 1
fi
