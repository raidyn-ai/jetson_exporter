package collector

import (
	"errors"
	"io/fs"
	"regexp"
	"strconv"
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/raidyn-ai/jetson_exporter/internal/sysfs"
)

var powerModeDesc = prometheus.NewDesc(namespace+"_power_mode_info",
	"The active nvpmodel power mode; always 1.", []string{"mode"}, nil)

var powerModel = regexp.MustCompile(`< POWER_MODEL ID=(\d+) NAME=(\S+) >`)

type powerModeCollector struct{ fsys fs.FS }

func newPowerModeCollector(fsys fs.FS) subCollector { return &powerModeCollector{fsys: fsys} }

func (p *powerModeCollector) name() string { return "powermode" }

func (p *powerModeCollector) update(ch chan<- prometheus.Metric) error {
	status, err := sysfs.ReadString(p.fsys, "var/lib/nvpmodel/status")
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	id, err := strconv.Atoi(strings.TrimPrefix(status, "pmode:"))
	if err != nil {
		return err
	}
	mode := strconv.Itoa(id)
	if conf, err := sysfs.ReadString(p.fsys, "etc/nvpmodel.conf"); err == nil {
		for _, m := range powerModel.FindAllStringSubmatch(conf, -1) {
			if m[1] == mode {
				mode = m[2]
				break
			}
		}
	}
	ch <- prometheus.MustNewConstMetric(powerModeDesc, prometheus.GaugeValue, 1, mode)
	return nil
}
