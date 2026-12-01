
#!/usr/bin/env bash
set -Eeuo pipefail

[[ $EUID -eq 0 ]] || exit 1

echo "PAYA 3X-UI removal"
echo "The database will be preserved."

read -rp "Continue? [y/N]: " CONFIRM

[[ "$CONFIRM" == "y" || "$CONFIRM" == "Y" ]] || exit 0

systemctl disable --now paya-3x-ui || true

rm -f /etc/systemd/system/paya-3x-ui.service
rm -f /etc/paya-3x-ui/paya.env

systemctl daemon-reload

echo "Service and configuration removed."
echo "Application data has NOT been deleted."
echo "Review /opt/paya-3x-ui before manually removing it."
