package collector

import (
	"testing"
	"testing/fstest"
)

func TestPowerModeThor(t *testing.T) {
	if _, ok := sample(t, newTestCollector(t, thor, nil), "jetson_power_mode_info", map[string]string{"mode": "120W"}); !ok {
		t.Error("no mode 120W")
	}
}

func TestPowerModeAGXOrin(t *testing.T) {
	if _, ok := sample(t, newTestCollector(t, agxOrin, nil), "jetson_power_mode_info", map[string]string{"mode": "MAXN"}); !ok {
		t.Error("no mode MAXN")
	}
}

func TestPowerModeWithoutConfig(t *testing.T) {
	fsys := fstest.MapFS{"var/lib/nvpmodel/status": {Data: []byte("pmode:0003\n")}}
	if _, ok := sample(t, New(Config{FS: fsys}), "jetson_power_mode_info", map[string]string{"mode": "3"}); !ok {
		t.Error("no mode 3 from the bare ID")
	}
}

func TestPowerModeMissingStatus(t *testing.T) {
	c := New(Config{FS: fstest.MapFS{}})
	if n := count(t, c, "jetson_power_mode_info"); n != 0 {
		t.Errorf("%d series without a status file", n)
	}
	if v, _ := sample(t, c, "jetson_collector_success", map[string]string{"collector": "powermode"}); v != 1 {
		t.Errorf("powermode success = %v, want 1", v)
	}
}
