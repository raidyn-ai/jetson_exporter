#!/bin/sh
# Debian prerm: "remove", or "upgrade <new version>" (then postinst restarts the service and keeps it enabled or not).
set -e
if [ "${1:-}" = remove ] && [ -d /run/systemd/system ]; then
	systemctl disable --now jetson_exporter.service || true
fi
