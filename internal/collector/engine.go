package collector

import (
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/raidyn-ai/jetson_exporter/internal/sysfs"
)

var engineFrequencyDesc = prometheus.NewDesc(namespace+"_engine_frequency_hertz",
	"Current clock of a hardware engine (video, image, vision) by its devfreq device.", []string{"engine", "device"}, nil)

var deviceIndex = regexp.MustCompile(`-\d+$`)

// engineLabel names an engine after its devfreq device: "15340000.vic" -> "vic", "gpu-nvd-0" -> "nvd".
func engineLabel(device string) string {
	name := strings.ToLower(device)
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return deviceIndex.ReplaceAllString(strings.TrimPrefix(name, "gpu-"), "")
}

type engineCollector struct{ fsys fs.FS }

func newEngineCollector(fsys fs.FS) subCollector { return &engineCollector{fsys: fsys} }

func (e *engineCollector) name() string { return "engine" }

func (e *engineCollector) update(ch chan<- prometheus.Metric) error {
	devices, err := fs.Glob(e.fsys, "sys/class/devfreq/*")
	if err != nil {
		return err
	}
	for _, dir := range devices {
		device := path.Base(dir)
		if isGPUDevfreq(device) {
			continue
		}
		if hz, err := sysfs.ReadInt(e.fsys, path.Join(dir, "cur_freq")); err == nil {
			ch <- prometheus.MustNewConstMetric(engineFrequencyDesc, prometheus.GaugeValue, float64(hz), engineLabel(device), device)
		}
	}
	return nil
}
