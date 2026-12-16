package collector

import (
	"io/fs"
	"log/slog"
	"path"
	"strings"
	"sync/atomic"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/raidyn-ai/jetson_exporter/internal/sysfs"
)

var (
	gpuPoweredDesc = prometheus.NewDesc(namespace+"_gpu_powered",
		"Whether the GPU is powered (1) or powered down (0), judged by its thermal zone.", nil, nil)
	gpuLoadDesc = prometheus.NewDesc(namespace+"_gpu_load_ratio",
		"GPU load (0-1); 0 while the GPU is powered down.", nil, nil)
	gpuFrequencyDesc = prometheus.NewDesc(namespace+"_gpu_frequency_hertz",
		"GPU clock: current, min and max.", []string{"state"}, nil)
)

type gpuCollector struct {
	fsys          fs.FS
	gpu           GPUUtilizer
	log           *slog.Logger
	loggedNVMLErr atomic.Bool
}

func newGPUCollector(fsys fs.FS, gpu GPUUtilizer, log *slog.Logger) subCollector {
	return &gpuCollector{fsys: fsys, gpu: gpu, log: log}
}

func (g *gpuCollector) name() string { return "gpu" }

// isGPUDevfreq tells the GPU's devfreq device (17000000.gpu on Orin, gpu-gpc-0 on Thor) from the engines'.
func isGPUDevfreq(name string) bool {
	return strings.HasSuffix(name, ".gpu") || strings.HasPrefix(name, "gpu-gpc")
}

func (g *gpuCollector) update(ch chan<- prometheus.Metric) error {
	devfreq := ""
	devices, err := fs.Glob(g.fsys, "sys/class/devfreq/*")
	if err != nil {
		return err
	}
	for _, d := range devices {
		if isGPUDevfreq(path.Base(d)) {
			devfreq = d
			break
		}
	}

	powered, known := g.powered()
	if known {
		ch <- prometheus.MustNewConstMetric(gpuPoweredDesc, prometheus.GaugeValue, boolValue(powered))
	}
	poweredDown := known && !powered

	if devfreq != "" {
		for _, f := range []struct{ file, state string }{{"cur_freq", "current"}, {"min_freq", "min"}, {"max_freq", "max"}} {
			if poweredDown && f.state == "current" {
				continue // a powered-down GPU's devfreq keeps reporting a stale clock
			}
			if hz, err := sysfs.ReadInt(g.fsys, path.Join(devfreq, f.file)); err == nil {
				ch <- prometheus.MustNewConstMetric(gpuFrequencyDesc, prometheus.GaugeValue, float64(hz), f.state)
			}
		}
	}

	switch {
	case poweredDown:
		ch <- prometheus.MustNewConstMetric(gpuLoadDesc, prometheus.GaugeValue, 0)
	case devfreq != "" && exists(g.fsys, path.Join(devfreq, "device/load")):
		if load, err := sysfs.ReadInt(g.fsys, path.Join(devfreq, "device/load")); err == nil {
			ch <- prometheus.MustNewConstMetric(gpuLoadDesc, prometheus.GaugeValue, float64(load)/1000)
		}
	case g.gpu != nil:
		percent, err := g.gpu.Utilization()
		if err != nil {
			if !g.loggedNVMLErr.Swap(true) {
				g.log.Info("no GPU load from NVML", "err", err)
			}
			return nil
		}
		ch <- prometheus.MustNewConstMetric(gpuLoadDesc, prometheus.GaugeValue, percent/100)
	}
	return nil
}

// powered reads the GPU thermal zone: unavailable (EAGAIN) means powered down. known is false without such a zone.
func (g *gpuCollector) powered() (powered, known bool) {
	zones, _ := fs.Glob(g.fsys, "sys/class/thermal/thermal_zone*")
	for _, dir := range zones {
		if typ, _ := sysfs.ReadString(g.fsys, path.Join(dir, "type")); typ != "gpu-thermal" {
			continue
		}
		_, err := sysfs.ReadInt(g.fsys, path.Join(dir, "temp"))
		if err == nil {
			return true, true
		}
		if sysfs.IsUnavailable(err) {
			return false, true
		}
		return false, false
	}
	return false, false
}

func exists(fsys fs.FS, name string) bool {
	_, err := fs.Stat(fsys, name)
	return err == nil
}

func boolValue(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
