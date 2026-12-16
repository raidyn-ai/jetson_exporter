#!/bin/sh
# Debian postinst: "configure <previously configured version>"; the version is empty on a fresh install.
set -e
if ! getent passwd jetson_exporter >/dev/null; then
	useradd --system --no-create-home --home-dir /nonexistent --shell /usr/sbin/nologin jetson_exporter
fi
# NVML, for the GPU load on Thor, needs access to the NVIDIA device nodes. Everything else works without these groups.
for group in video render; do
	if getent group "$group" >/dev/null; then
		usermod -aG "$group" jetson_exporter
	else
		echo "jetson_exporter: group $group not found: GPU load on Thor needs access to the NVIDIA device nodes, see README" >&2
	fi
done
if [ -d /run/systemd/system ]; then
	systemctl daemon-reload
	if [ -z "${2:-}" ]; then
		systemctl enable --now jetson_exporter.service
	else
		# An upgrade: keep whatever the admin chose (enabled or not), restart only if it's running.
		systemctl try-restart jetson_exporter.service
	fi
fi
