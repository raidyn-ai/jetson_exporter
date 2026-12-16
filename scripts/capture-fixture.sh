#!/bin/sh
# Records the files jetson_exporter reads on a Jetson, as a txtar archive on stdout, for use as a test fixture.
# It only reads: nothing is written on the device, and no root is needed.
#
#   ssh user@device sh -s < scripts/capture-fixture.sh > testdata/fixtures/<board>-r<l4t>.txtar
#
# Name the fixture after the board and L4T version (e.g. agx-orin-r36.4.3), never after the device. A file that exists
# but can't be read right now (a powered-down GPU's thermal zone, for instance) is recorded as <file>.errno.
set -u

# emit FILE: one archive member for FILE, under its path without the leading slash. NUL bytes become newlines.
emit() {
	[ -e "$1" ] || return 0
	err=$({ cat -- "$1" >/dev/null; } 2>&1)
	case $err in
	"") printf -- '-- %s --\n' "${1#/}"; cat -- "$1" | tr '\0' '\n' | sed '$a\' ;;
	*"Resource temporarily unavailable"*) printf -- '-- %s.errno --\nEAGAIN\n' "${1#/}" ;;
	*"No data available"*) printf -- '-- %s.errno --\nENODATA\n' "${1#/}" ;;
	*) echo "capture-fixture: skipped $1: $err" >&2 ;;
	esac
}

for z in /sys/class/thermal/thermal_zone*; do
	emit "$z/type"
	emit "$z/temp"
done

for h in /sys/class/hwmon/hwmon*; do
	emit "$h/name"
	case $(cat "$h/name" 2>/dev/null) in
	ina3221) for f in "$h"/in*_label "$h"/in*_input "$h"/curr*_input; do emit "$f"; done ;;
	ina238) for f in label in1_input curr1_input power1_input; do emit "$h/$f"; done ;;
	pwmfan) for f in pwm1 fan1_input; do emit "$h/$f"; done ;;
	pwm_tach) emit "$h/rpm" ;;
	esac
done

for d in /sys/class/devfreq/*; do
	for f in cur_freq min_freq max_freq device/load; do emit "$d/$f"; done
done

emit /sys/firmware/devicetree/base/model
emit /sys/firmware/devicetree/base/compatible
emit /var/lib/nvpmodel/status

if [ -r /etc/nv_tegra_release ]; then
	printf -- '-- etc/nv_tegra_release --\n'
	head -n 1 /etc/nv_tegra_release
fi
if [ -r /etc/nvpmodel.conf ]; then
	printf -- '-- etc/nvpmodel.conf --\n'
	grep -E '^< POWER_MODEL ID=' /etc/nvpmodel.conf
fi
