package collector

import "testing"

func TestThermalAGXOrin(t *testing.T) {
	c := newTestCollector(t, agxOrin, nil)
	for _, zone := range []string{"cpu", "gpu", "tj"} {
		if v, ok := sample(t, c, "jetson_temperature_celsius", map[string]string{"zone": zone}); !ok || v < 10 || v > 110 {
			t.Errorf("zone %s: %v (present %v)", zone, v, ok)
		}
	}
	if _, ok := sample(t, c, "jetson_temperature_celsius", map[string]string{"zone": "cv0"}); ok {
		t.Error("cv0 returns EAGAIN on the device but has a sample")
	}
}

func TestThermalEAGAINSkipped(t *testing.T) {
	c := newTestCollector(t, synthetic, nil)
	if _, ok := sample(t, c, "jetson_temperature_celsius", map[string]string{"zone": "gpu"}); ok {
		t.Error("powered-down gpu zone has a sample")
	}
	if v, _ := sample(t, c, "jetson_collector_success", map[string]string{"collector": "thermal"}); v != 1 {
		t.Errorf("thermal success = %v, want 1", v)
	}
}

func TestThermalDuplicateZoneType(t *testing.T) {
	c := newTestCollector(t, synthetic, nil)
	if n := count(t, c, "jetson_temperature_celsius"); n != 1 {
		t.Errorf("got %d series, want 1 (one soc0; gpu unreadable)", n)
	}
	if v, _ := sample(t, c, "jetson_temperature_celsius", map[string]string{"zone": "soc0"}); v != 40 {
		t.Errorf("soc0 = %v, want 40 (the first zone wins)", v)
	}
}
