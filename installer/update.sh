
#!/usr/bin/env bash
set -Eeuo pipefail

[[ $EUID -eq 0 ]] || exit 1

SOURCE="$(cd "$(dirname "$0")/.." && pwd)"
APP="/opt/paya-3x-ui"

if [[ ! -d "$APP" ]]; then
    echo "PAYA installation not found."
    exit 1
fi

bash "$(dirname "$0")/backup.sh"

systemctl stop paya-3x-ui

cp -a "$SOURCE/backend/." "$APP/backend/"
cp -a "$SOURCE/frontend/." "$APP/frontend/"
cp -a "$SOURCE/agent/." "$APP/agent/"

cd "$APP/backend"

go mod tidy
go build -trimpath -o "$APP/paya-server.new" .

install -o paya-ui -g paya-ui -m 750 \
    "$APP/paya-server.new" "$APP/paya-server"

chown -R paya-ui:paya-ui "$APP/backend" "$APP/frontend"

systemctl start paya-3x-ui

echo "PAYA updated."
