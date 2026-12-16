package collector

import (
	"io/fs"
	"log/slog"
	"path"
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/raidyn-ai/jetson_exporter/internal/sysfs"
)

var temperatureDesc = prometheus.NewDesc(namespace+"_temperature_celsius",
	"Temperature of a thermal zone.", []string{"zone"}, nil)

type thermalCollector struct {
	fsys fs.FS
	log  *slog.Logger
}

func newThermalCollector(fsys fs.FS, log *slog.Logger) subCollector {
	return &thermalCollector{fsys: fsys, log: log}
}

func (t *thermalCollector) name() string { return "thermal" }

func (t *thermalCollector) update(ch chan<- prometheus.Metric) error {
	zones, err := globNumeric(t.fsys, "sys/class/thermal/thermal_zone*")
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, dir := range zones {
		typ, err := sysfs.ReadString(t.fsys, path.Join(dir, "type"))
		if err != nil {
			continue
		}
		zone := strings.TrimSuffix(typ, "-thermal")
		if seen[zone] {
			continue
		}
		milli, err := sysfs.ReadInt(t.fsys, path.Join(dir, "temp"))
		if err != nil {
			if !sysfs.IsUnavailable(err) {
				t.log.Debug("thermal zone unreadable", "zone", zone, "err", err)
			}
			continue
		}
		seen[zone] = true
		ch <- prometheus.MustNewConstMetric(temperatureDesc, prometheus.GaugeValue, float64(milli)/1000, zone)
	}
	return nil
}
