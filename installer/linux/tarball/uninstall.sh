#!/bin/sh
# Removes what install.sh installed. Keeps /etc/fleetconnect/config.yaml
# and /var/log/fleetconnect unless run with --purge, matching the .deb's
# remove vs purge (§11). Either way, revoke the credential in ngrok.
set -e

if command -v systemctl >/dev/null 2>&1 && [ -d /run/systemd/system ]; then
    systemctl stop fleetconnect || true
    systemctl disable fleetconnect || true
    rm -f /etc/systemd/system/fleetconnect.service
    systemctl daemon-reload || true
fi

rm -f /usr/bin/fleetconnect

if [ "$1" = "--purge" ]; then
    rm -rf /etc/fleetconnect /var/log/fleetconnect
fi
