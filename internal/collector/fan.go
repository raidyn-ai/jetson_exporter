package collector

import (
	"io/fs"
	"path"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/raidyn-ai/jetson_exporter/internal/sysfs"
)

var (
	fanSpeedDesc = prometheus.NewDesc(namespace+"_fan_speed_ratio", "Fan PWM duty cycle (0-1).", []string{"fan"}, nil)
	fanRPMDesc   = prometheus.NewDesc(namespace+"_fan_rpm", "Fan speed from its tachometer.", []string{"fan"}, nil)
)

const fanName = "pwmfan"

type fanCollector struct{ fsys fs.FS }

func newFanCollector(fsys fs.FS) subCollector { return &fanCollector{fsys: fsys} }

func (f *fanCollector) name() string { return "fan" }

func (f *fanCollector) update(ch chan<- prometheus.Metric) error {
	monitors, err := globNumeric(f.fsys, "sys/class/hwmon/hwmon*")
	if err != nil {
		return err
	}
	var speed, rpm *float64
	for _, dir := range monitors {
		switch name, _ := sysfs.ReadString(f.fsys, path.Join(dir, "name")); name {
		case "pwmfan":
			if pwm, err := sysfs.ReadInt(f.fsys, path.Join(dir, "pwm1")); err == nil && speed == nil {
				v := float64(pwm) / 255
				speed = &v
			}
			if r, err := sysfs.ReadInt(f.fsys, path.Join(dir, "fan1_input")); err == nil && rpm == nil {
				v := float64(r)
				rpm = &v
			}
		case "pwm_tach":
			if r, err := sysfs.ReadInt(f.fsys, path.Join(dir, "rpm")); err == nil {
				v := float64(r)
				rpm = &v // the separate tachometer wins over pwmfan's own fan1_input
			}
		}
	}
	if speed != nil {
		ch <- prometheus.MustNewConstMetric(fanSpeedDesc, prometheus.GaugeValue, *speed, fanName)
	}
	if rpm != nil {
		ch <- prometheus.MustNewConstMetric(fanRPMDesc, prometheus.GaugeValue, *rpm, fanName)
	}
	return nil
}
