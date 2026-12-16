package collector

import "testing"

func TestEngineLabel(t *testing.T) {
	for device, want := range map[string]string{
		"15340000.vic":   "vic",
		"gpu-nvd-0":      "nvd",
		"8188050000.vic": "vic",
		"bwmgr":          "bwmgr",
		"15A50000.OFA":   "ofa",
	} {
		if got := engineLabel(device); got != want {
			t.Errorf("engineLabel(%q) = %q, want %q", device, got, want)
		}
	}
}

func TestEngineSkipsGPU(t *testing.T) {
	c := newTestCollector(t, thor, nil)
	if _, ok := sample(t, c, "jetson_engine_frequency_hertz", map[string]string{"device": "gpu-gpc-0"}); ok {
		t.Error("GPU published as an engine")
	}
	if _, ok := sample(t, c, "jetson_engine_frequency_hertz", map[string]string{"device": "gpu-nvd-0", "engine": "nvd"}); !ok {
		t.Error("no gpu-nvd-0")
	}
}

func TestEngineSameEngineTwoDevices(t *testing.T) {
	c := newTestCollector(t, synthetic, nil)
	for _, device := range []string{"15380000.nvjpg", "15540000.nvjpg"} {
		if _, ok := sample(t, c, "jetson_engine_frequency_hertz", map[string]string{"engine": "nvjpg", "device": device}); !ok {
			t.Errorf("no nvjpg series for %s", device)
		}
	}
}
