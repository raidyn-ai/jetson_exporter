package collector

import (
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/prometheus/client_golang/prometheus"

	"github.com/raidyn-ai/jetson_exporter/internal/sysfs"
)

var (
	powerLabels = []string{"rail", "sensor"}
	voltsDesc   = prometheus.NewDesc(namespace+"_power_volts", "Voltage of a power rail.", powerLabels, nil)
	amperesDesc = prometheus.NewDesc(namespace+"_power_amperes", "Current of a power rail.", powerLabels, nil)
	wattsDesc   = prometheus.NewDesc(namespace+"_power_watts",
		"Power of a rail. Rails overlap and don't cover the whole board, so their sum is not a total.", powerLabels, nil)
	inputWattsDesc = prometheus.NewDesc(namespace+"_power_input_watts",
		"Power of the rail that measures the board's total input, where the board has one.", []string{"rail"}, nil)
)

// inputRails are the rails that measure total input power, most preferred first.
var inputRails = []string{"VIN", "VDD_IN", "POM_5V_IN"}

type rail struct {
	name, sensor   string
	volts, amperes *float64
	watts          *float64
}

type powerCollector struct{ fsys fs.FS }

func newPowerCollector(fsys fs.FS) subCollector { return &powerCollector{fsys: fsys} }

func (p *powerCollector) name() string { return "power" }

func (p *powerCollector) update(ch chan<- prometheus.Metric) error {
	monitors, err := globNumeric(p.fsys, "sys/class/hwmon/hwmon*")
	if err != nil {
		return err
	}
	var rails []rail
	seen := map[string]bool{}
	add := func(r rail) {
		key := r.name + "\x00" + r.sensor
		if seen[key] {
			return
		}
		seen[key] = true
		rails = append(rails, r)
	}
	for _, dir := range monitors {
		switch name, _ := sysfs.ReadString(p.fsys, path.Join(dir, "name")); name {
		case "ina3221":
			for _, r := range p.ina3221(dir) {
				add(r)
			}
		case "ina238":
			add(p.ina238(dir))
		}
	}
	for _, r := range rails {
		if r.volts != nil {
			ch <- prometheus.MustNewConstMetric(voltsDesc, prometheus.GaugeValue, *r.volts, r.name, r.sensor)
		}
		if r.amperes != nil {
			ch <- prometheus.MustNewConstMetric(amperesDesc, prometheus.GaugeValue, *r.amperes, r.name, r.sensor)
		}
		if r.watts != nil {
			ch <- prometheus.MustNewConstMetric(wattsDesc, prometheus.GaugeValue, *r.watts, r.name, r.sensor)
		}
	}
	for _, input := range inputRails {
		for _, r := range rails {
			if r.name == input && r.watts != nil {
				ch <- prometheus.MustNewConstMetric(inputWattsDesc, prometheus.GaugeValue, *r.watts, r.name)
				return nil
			}
		}
	}
	return nil
}

// ina3221 reads the labelled channels of an INA3221 (values in mV and mA). Channel 7 ("sum of shunt voltages") and
// unconnected channels ("NC") aren't rails.
func (p *powerCollector) ina3221(dir string) []rail {
	labels, _ := globNumeric(p.fsys, path.Join(dir, "in*_label"))
	var rails []rail
	for _, labelPath := range labels {
		label, err := sysfs.ReadString(p.fsys, labelPath)
		if err != nil || label == "" || label == "NC" || strings.EqualFold(label, "sum of shunt voltages") {
			continue
		}
		var channel int
		if _, err := fmt.Sscanf(path.Base(labelPath), "in%d_label", &channel); err != nil {
			continue
		}
		r := rail{name: label, sensor: "ina3221"}
		r.volts = p.scaled(path.Join(dir, fmt.Sprintf("in%d_input", channel)), 1e3)
		r.amperes = p.scaled(path.Join(dir, fmt.Sprintf("curr%d_input", channel)), 1e3)
		if r.volts != nil && r.amperes != nil {
			w := *r.volts * *r.amperes
			r.watts = &w
		}
		rails = append(rails, r)
	}
	return rails
}

// ina238 reads an INA238, which measures the system input on Thor: bus voltage in mV, current in mA, power in µW.
func (p *powerCollector) ina238(dir string) rail {
	name, err := sysfs.ReadString(p.fsys, path.Join(dir, "label"))
	if err != nil || name == "" {
		name = "VIN"
	}
	return rail{
		name:    name,
		sensor:  "ina238",
		volts:   p.scaled(path.Join(dir, "in1_input"), 1e3),
		amperes: p.scaled(path.Join(dir, "curr1_input"), 1e3),
		watts:   p.scaled(path.Join(dir, "power1_input"), 1e6),
	}
}

// scaled reads an integer file and divides it by div; nil when the file can't be read.
func (p *powerCollector) scaled(name string, div float64) *float64 {
	v, err := sysfs.ReadInt(p.fsys, name)
	if err != nil {
		return nil
	}
	f := float64(v) / div
	return &f
}
