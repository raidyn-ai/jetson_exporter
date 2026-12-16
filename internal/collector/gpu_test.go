package collector

import (
	"errors"
	"testing"
)

func TestGPUOrinLoadFile(t *testing.T) {
	gpu := &fakeGPU{percent: 99}
	c := newTestCollector(t, agxOrin, gpu)
	if v, ok := sample(t, c, "jetson_gpu_load_ratio", nil); !ok || v < 0 || v > 1 {
		t.Errorf("load = %v (present %v)", v, ok)
	}
	if v, _ := sample(t, c, "jetson_gpu_powered", nil); v != 1 {
		t.Errorf("powered = %v, want 1", v)
	}
	if gpu.calls != 0 {
		t.Errorf("NVML asked %d times on Orin", gpu.calls)
	}
	if v, ok := sample(t, c, "jetson_gpu_frequency_hertz", map[string]string{"state": "current"}); !ok || v <= 0 {
		t.Errorf("current frequency = %v (present %v)", v, ok)
	}
}

func TestGPUThorUsesNVML(t *testing.T) {
	gpu := &fakeGPU{percent: 42}
	c := newTestCollector(t, thor, gpu)
	if v, _ := sample(t, c, "jetson_gpu_load_ratio", nil); v != 0.42 {
		t.Errorf("load = %v, want 0.42", v)
	}
	if gpu.calls != 1 {
		t.Errorf("NVML asked %d times in one collection, want 1", gpu.calls)
	}
	if v, _ := sample(t, c, "jetson_gpu_powered", nil); v != 1 {
		t.Errorf("powered = %v, want 1", v)
	}
}

func TestGPUPoweredDownThor(t *testing.T) {
	gpu := &fakeGPU{percent: 42}
	c := newTestCollector(t, synthetic, gpu)
	if v, ok := sample(t, c, "jetson_gpu_powered", nil); !ok || v != 0 {
		t.Errorf("powered = %v (present %v), want 0", v, ok)
	}
	if v, ok := sample(t, c, "jetson_gpu_load_ratio", nil); !ok || v != 0 {
		t.Errorf("load = %v (present %v), want 0", v, ok)
	}
	if gpu.calls != 0 {
		t.Errorf("NVML asked %d times while the GPU is powered down", gpu.calls)
	}
	if _, ok := sample(t, c, "jetson_gpu_frequency_hertz", map[string]string{"state": "current"}); ok {
		t.Error("stale current frequency published while powered down")
	}
	if v, _ := sample(t, c, "jetson_gpu_frequency_hertz", map[string]string{"state": "max"}); v != 1.575e9 {
		t.Errorf("max = %v", v)
	}
}

func TestGPUNVMLErrorNoSample(t *testing.T) {
	c := newTestCollector(t, thor, &fakeGPU{err: errors.New("nvml: library not available")})
	if _, ok := sample(t, c, "jetson_gpu_load_ratio", nil); ok {
		t.Error("load sample despite NVML error")
	}
	if v, _ := sample(t, c, "jetson_collector_success", map[string]string{"collector": "gpu"}); v != 1 {
		t.Errorf("gpu success = %v, want 1", v)
	}
}

func TestGPUNilUtilizer(t *testing.T) {
	c := newTestCollector(t, thor, nil)
	if _, ok := sample(t, c, "jetson_gpu_load_ratio", nil); ok {
		t.Error("load sample without NVML")
	}
}
