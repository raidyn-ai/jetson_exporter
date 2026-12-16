// Package collector turns what a Jetson exposes in sysfs (and, for the Thor GPU load, NVML) into Prometheus metrics.
//
// Everything is read inside Collect: there is no background polling. Each part (board, thermal, power, ...) is a
// sub-collector that works on its own; one that fails doesn't stop the others, and a value that can't be read gives
// no sample rather than a made-up one.
package collector

import (
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/raidyn-ai/jetson_exporter/internal/sysfs"
)

const namespace = "jetson"

// GPUUtilizer reports the GPU's utilisation in percent (0–100). It is only asked on boards without a GPU load file.
type GPUUtilizer interface {
	Utilization() (percent float64, err error)
}

// Config is what a JetsonCollector reads from.
type Config struct {
	// FS is rooted at the device's / (or a fixture), so paths are like "sys/class/thermal".
	FS fs.FS
	// GPU may be nil: then there's no GPU load on boards without a load file.
	GPU    GPUUtilizer
	Logger *slog.Logger
}

type subCollector interface {
	name() string
	update(ch chan<- prometheus.Metric) error
}

// JetsonCollector is an unchecked prometheus.Collector: its series depend on the board.
type JetsonCollector struct {
	cfg  Config
	subs []subCollector
}

var (
	successDesc = prometheus.NewDesc(namespace+"_collector_success",
		"Whether the collector's last collection succeeded (1) or failed (0).", []string{"collector"}, nil)
	durationDesc = prometheus.NewDesc(namespace+"_collector_duration_seconds",
		"How long the collector's last collection took.", []string{"collector"}, nil)
)

// New returns a collector for the board cfg.FS describes.
func New(cfg Config) *JetsonCollector {
	if cfg.Logger == nil {
		cfg.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &JetsonCollector{cfg: cfg, subs: []subCollector{
		newBoardCollector(cfg.FS),
		newThermalCollector(cfg.FS, cfg.Logger),
		newPowerCollector(cfg.FS),
		newGPUCollector(cfg.FS, cfg.GPU, cfg.Logger),
		newEngineCollector(cfg.FS),
		newFanCollector(cfg.FS),
		newPowerModeCollector(cfg.FS),
	}}
}

// Describe sends nothing, which makes this an unchecked collector.
func (c *JetsonCollector) Describe(chan<- *prometheus.Desc) {}

// Collect runs every sub-collector and reports its success and duration.
func (c *JetsonCollector) Collect(ch chan<- prometheus.Metric) {
	for _, sub := range c.subs {
		start := time.Now()
		success := 1.0
		if err := sub.update(ch); err != nil {
			success = 0
			c.cfg.Logger.Warn("collector failed", "collector", sub.name(), "err", err)
		}
		ch <- prometheus.MustNewConstMetric(durationDesc, prometheus.GaugeValue, time.Since(start).Seconds(), sub.name())
		ch <- prometheus.MustNewConstMetric(successDesc, prometheus.GaugeValue, success, sub.name())
	}
}

const compatiblePath = "sys/firmware/devicetree/base/compatible"

// IsJetson reports whether fsys is a Jetson: its device tree is compatible with an nvidia,tegra SoC.
func IsJetson(fsys fs.FS) bool {
	s, err := sysfs.ReadString(fsys, compatiblePath)
	if err != nil {
		return false
	}
	for _, entry := range splitList(s) {
		if strings.HasPrefix(entry, "nvidia,tegra") {
			return true
		}
	}
	return false
}

// splitList splits a device-tree string list, which is NUL-separated on the device and newline-separated in fixtures.
func splitList(s string) []string {
	return strings.FieldsFunc(s, func(r rune) bool { return r == 0 || r == '\n' })
}
