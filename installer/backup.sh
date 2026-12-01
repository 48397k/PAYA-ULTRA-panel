
#!/usr/bin/env bash
set -Eeuo pipefail

[[ $EUID -eq 0 ]] || {
    echo "Run as root."
    exit 1
}

SOURCE="/opt/paya-3x-ui"
DEST="/var/backups/paya-3x-ui"

mkdir -p "$DEST"
chmod 700 "$DEST"

DATE="$(date +%Y%m%d-%H%M%S)"

tar -czf "$DEST/paya-$DATE.tar.gz" \
    "$SOURCE/data" \
    /etc/paya-3x-ui

chmod 600 "$DEST/paya-$DATE.tar.gz"

echo "Backup created:"
echo "$DEST/paya-$DATE.tar.gz"
