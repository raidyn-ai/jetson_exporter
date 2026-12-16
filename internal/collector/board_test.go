package collector

import (
	"testing"
	"testing/fstest"
)

func TestBoardInfoOrinNano(t *testing.T) {
	c := newTestCollector(t, orinNano, nil)
	if _, ok := sample(t, c, "jetson_info", map[string]string{"module": "p3767-0005", "soc": "tegra234", "l4t": "39.2.2"}); !ok {
		t.Error("no jetson_info with module p3767-0005, soc tegra234, l4t 39.2.2")
	}
}

func TestBoardInfoThor(t *testing.T) {
	assertMetrics(t, newTestCollector(t, thor, nil), `
# HELP jetson_info Jetson board identity; always 1.
# TYPE jetson_info gauge
jetson_info{l4t="38.2.1",model="NVIDIA Jetson AGX Thor Developer Kit",module="p3834-0008",soc="tegra264"} 1
`, "jetson_info")
}

func TestBoardInfoAGXOrin(t *testing.T) {
	if _, ok := sample(t, newTestCollector(t, agxOrin, nil), "jetson_info", map[string]string{"module": "p3701-0005", "soc": "tegra234", "l4t": "36.4.3"}); !ok {
		t.Error("no jetson_info with module p3701-0005, soc tegra234, l4t 36.4.3")
	}
}

func TestBoardInfoStripsNUL(t *testing.T) {
	c := newTestCollector(t, synthetic, nil)
	if _, ok := sample(t, c, "jetson_info", map[string]string{"model": "NVIDIA Jetson AGX Thor Developer Kit"}); !ok {
		t.Error("model label not trimmed")
	}
}

func TestModuleFromCompatibleWithoutExactEntry(t *testing.T) {
	module, soc := parseCompatible("nvidia,p3971-0080+p3834-0000-super\x00nvidia,tegra264\x00")
	if module != "p3834-0000" || soc != "tegra264" {
		t.Errorf("got module %q soc %q", module, soc)
	}
}

func TestIsJetson(t *testing.T) {
	for _, name := range []string{agxOrin, thor} {
		c := newTestCollector(t, name, nil)
		if !IsJetson(c.cfg.FS) {
			t.Errorf("%s: IsJetson false", name)
		}
	}
	if IsJetson(fstest.MapFS{}) {
		t.Error("empty fs: IsJetson true")
	}
	x86 := fstest.MapFS{"sys/firmware/devicetree/base/compatible": {Data: []byte("raspberrypi,4-model-b\x00brcm,bcm2711\x00")}}
	if IsJetson(x86) {
		t.Error("raspberry pi: IsJetson true")
	}
}

func TestCollectorSuccessMetrics(t *testing.T) {
	c := newTestCollector(t, thor, nil)
	if v, ok := sample(t, c, "jetson_collector_success", map[string]string{"collector": "board"}); !ok || v != 1 {
		t.Errorf("board success = %v (present %v)", v, ok)
	}
	if _, ok := sample(t, c, "jetson_collector_duration_seconds", map[string]string{"collector": "board"}); !ok {
		t.Error("no board duration")
	}
}

func TestBoardFailsWithoutModel(t *testing.T) {
	c := New(Config{FS: fstest.MapFS{}})
	if v, _ := sample(t, c, "jetson_collector_success", map[string]string{"collector": "board"}); v != 0 {
		t.Errorf("board success = %v, want 0", v)
	}
}
