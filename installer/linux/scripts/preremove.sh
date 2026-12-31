#!/bin/sh
# Stops and disables the service before removal. Doesn't touch
# /etc/fleetconnect/config.yaml: it's never part of this package's
# contents (it's rendered by postinstall.sh, not shipped with a src:), so
# dpkg/rpm don't track it. postremove.sh removes it on a Debian purge only;
# a plain remove or an RPM erase keeps it (§11).
set -e

systemctl stop fleetconnect || true
systemctl disable fleetconnect || true
