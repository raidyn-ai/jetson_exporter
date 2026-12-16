package collector

import (
	"math"
	"testing"
)

func TestPowerThor(t *testing.T) {
	c := newTestCollector(t, thor, nil)
	for _, rail := range []string{"VDD_GPU", "VDD_CPU_SOC_MSS", "VIN_SYS_5V0"} {
		if _, ok := sample(t, c, "jetson_power_watts", map[string]string{"rail": rail, "sensor": "ina3221"}); !ok {
			t.Errorf("no watts for ina3221 rail %s", rail)
		}
	}
	vin, ok := sample(t, c, "jetson_power_watts", map[string]string{"rail": "VIN", "sensor": "ina238"})
	if !ok {
		t.Fatal("no watts for ina238 rail VIN")
	}
	input, ok := sample(t, c, "jetson_power_input_watts", map[string]string{"rail": "VIN"})
	if !ok || input != vin {
		t.Errorf("input watts = %v (present %v), want %v", input, ok, vin)
	}
	if n := count(t, c, "jetson_power_input_watts"); n != 1 {
		t.Errorf("%d input series, want 1", n)
	}
}

func TestPowerINA238Units(t *testing.T) {
	c := newTestCollector(t, thor, nil)
	w, _ := sample(t, c, "jetson_power_watts", map[string]string{"rail": "VIN"})
	v, _ := sample(t, c, "jetson_power_volts", map[string]string{"rail": "VIN"})
	a, _ := sample(t, c, "jetson_power_amperes", map[string]string{"rail": "VIN"})
	if v < 5 || v > 60 || a <= 0 || a > 10 || w < 5 || w > 200 {
		t.Errorf("VIN implausible: %v V, %v A, %v W", v, a, w)
	}
}

func TestPowerAGXOrinNoInputRail(t *testing.T) {
	c := newTestCollector(t, agxOrin, nil)
	if n := count(t, c, "jetson_power_input_watts"); n != 0 {
		t.Errorf("%d input series, want 0", n)
	}
	if _, ok := sample(t, c, "jetson_power_watts", map[string]string{"rail": "sum of shunt voltages"}); ok {
		t.Error("sum of shunt voltages published as a rail")
	}
	if _, ok := sample(t, c, "jetson_power_watts", map[string]string{"rail": "VDD_GPU_SOC"}); !ok {
		t.Error("no VDD_GPU_SOC")
	}
}

func TestPowerOrinNanoInput(t *testing.T) {
	c := newTestCollector(t, orinNano, nil)
	if _, ok := sample(t, c, "jetson_power_input_watts", map[string]string{"rail": "VDD_IN"}); !ok {
		t.Error("no input rail VDD_IN")
	}
}

func TestPowerINA3221Computation(t *testing.T) {
	c := newTestCollector(t, synthetic, nil)
	// VDD_GPU on the first ina3221: 19760 mV, 320 mA.
	w, _ := sample(t, c, "jetson_power_watts", map[string]string{"rail": "VDD_GPU"})
	if math.Abs(w-19.76*0.32) > 1e-9 {
		t.Errorf("VDD_GPU watts = %v", w)
	}
}

func TestPowerMissingCurrent(t *testing.T) {
	c := newTestCollector(t, synthetic, nil)
	if v, ok := sample(t, c, "jetson_power_volts", map[string]string{"rail": "VDD_SOC"}); !ok || v != 5 {
		t.Errorf("VDD_SOC volts = %v (present %v)", v, ok)
	}
	for _, name := range []string{"jetson_power_amperes", "jetson_power_watts"} {
		if _, ok := sample(t, c, name, map[string]string{"rail": "VDD_SOC"}); ok {
			t.Errorf("%s for VDD_SOC without a current reading", name)
		}
	}
	if v, _ := sample(t, c, "jetson_collector_success", map[string]string{"collector": "power"}); v != 1 {
		t.Errorf("power success = %v", v)
	}
}

func TestPowerDuplicateRail(t *testing.T) {
	c := newTestCollector(t, synthetic, nil)
	if _, ok := sample(t, c, "jetson_power_watts", map[string]string{"rail": "NC"}); ok {
		t.Error("NC channel published")
	}
	if n := count(t, c, "jetson_power_volts"); n != 2 {
		t.Errorf("%d volts series, want 2 (VDD_GPU once, VDD_SOC)", n)
	}
	if v, _ := sample(t, c, "jetson_power_volts", map[string]string{"rail": "VDD_GPU"}); v != 19.76 {
		t.Errorf("VDD_GPU volts = %v, want the first chip's 19.76", v)
	}
}
