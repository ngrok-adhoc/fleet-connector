#!/bin/sh
# On a Debian purge (apt purge / dpkg --purge), remove the config (with
# its authtoken) and the logs. dpkg can't do this itself: config.yaml is
# rendered by postinstall.sh, not shipped as a package file, so it isn't a
# tracked conffile. A plain remove keeps both, and so does an RPM erase
# (rpm has no purge; it passes a number here, never "purge"). The
# credential itself still has to be revoked in ngrok.
set -e

if [ "$1" = "purge" ]; then
    rm -rf /etc/fleetconnect /var/log/fleetconnect
fi
