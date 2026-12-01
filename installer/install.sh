
#!/usr/bin/env bash
set -Eeuo pipefail

APP="/opt/paya-3x-ui"
SOURCE="$(cd "$(dirname "$0")/.." && pwd)"

if [[ $EUID -ne 0 ]]; then
    echo "Run as root."
    exit 1
fi

if ! command -v go >/dev/null 2>&1; then
    echo "Go is not installed."
    exit 1
fi

GO_VERSION="$(go version | awk '{print $3}' | sed 's/go//')"
echo "Go version: $GO_VERSION"

read -rp "Install path [$APP]: " INPUT
APP="${INPUT:-$APP}"

read -rp "Panel port [8080]: " PORT
PORT="${PORT:-8080}"

[[ "$PORT" =~ ^[0-9]+$ ]] &&
(( PORT >= 1024 && PORT <= 65535 )) ||
{
    echo "Invalid port."
    exit 1
}

read -rp "Admin username [paya]: " ADMIN
ADMIN="${ADMIN:-paya}"

read -rsp "Admin password (minimum 12 characters): " PASSWORD
echo

if (( ${#PASSWORD} < 12 )); then
    echo "Password is too short."
    exit 1
fi

read -rp "sing-box binary [/usr/bin/sing-box]: " ENGINE_BIN
ENGINE_BIN="${ENGINE_BIN:-/usr/bin/sing-box}"

if ! command -v "$ENGINE_BIN" >/dev/null 2>&1; then
    echo "sing-box binary not found."
    exit 1
fi

echo "[1/7] Creating directories..."

mkdir -p "$APP"
mkdir -p "$APP/data"

echo "[2/7] Copying project..."

cp -a "$SOURCE/backend" "$APP/"
cp -a "$SOURCE/frontend" "$APP/"
cp -a "$SOURCE/agent" "$APP/"

echo "[3/7] Building backend..."

cd "$APP/backend"
go mod tidy
go build -trimpath -o "$APP/paya-server" .

echo "[4/7] Creating service account..."

id paya-ui >/dev/null 2>&1 ||
useradd --system --home-dir "$APP" \
--shell /usr/sbin/nologin paya-ui

chown -R paya-ui:paya-ui "$APP"
chmod 700 "$APP/data"
chmod 750 "$APP/paya-server"

echo "[5/7] Writing configuration..."

mkdir -p /etc/paya-3x-ui

cat > /etc/paya-3x-ui/paya.env <<EOF
PAYA_LISTEN=127.0.0.1:$PORT
PAYA_DATA_DIR=$APP/data
PAYA_ADMIN_USER=$ADMIN
PAYA_ADMIN_PASSWORD=$PASSWORD
PAYA_ENGINE=sing-box
PAYA_ENGINE_BINARY=$ENGINE_BIN
PAYA_ENGINE_CONFIG=/etc/sing-box/config.json
PAYA_ENGINE_APPLY=false
PAYA_ENGINE_RESTART=false
PAYA_REALITY_PORT=8443
PAYA_REALITY_SERVER=example.com
PAYA_REALITY_DEST=example.com:443
PAYA_REALITY_SHORT_ID=0123456789abcdef
EOF

chmod 600 /etc/paya-3x-ui/paya.env
unset PASSWORD

echo "[6/7] Creating systemd service..."

cat > /etc/systemd/system/paya-3x-ui.service <<EOF
[Unit]
Description=PAYA 3X-UI ULTRA
After=network.target

[Service]
Type=simple
User=paya-ui
Group=paya-ui
WorkingDirectory=$APP
EnvironmentFile=/etc/paya-3x-ui/paya.env
ExecStart=$APP/paya-server
Restart=on-failure
RestartSec=5
NoNewPrivileges=true
PrivateTmp=true
ProtectHome=true
ProtectSystem=strict
ReadWritePaths=$APP/data

[Install]
WantedBy=multi-user.target
EOF

echo "[7/7] Starting service..."

systemctl daemon-reload
systemctl enable --now paya-3x-ui

echo ""
echo "=================================="
echo " PAYA 3X-UI INSTALLATION COMPLETE"
echo "=================================="
echo ""
echo "Service: paya-3x-ui"
echo "Port: $PORT"
echo ""
echo "SSH tunnel:"
echo "ssh -L $PORT:127.0.0.1:$PORT root@YOUR_VPS_IP"
echo ""
echo "Browser:"
echo "http://127.0.0.1:$PORT/login.html"
echo ""
echo "Engine apply is disabled by default."
