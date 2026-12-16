package collector

import "testing"

func TestFanThor(t *testing.T) {
	c := newTestCollector(t, thor, nil)
	if v, ok := sample(t, c, "jetson_fan_speed_ratio", map[string]string{"fan": "pwmfan"}); !ok || v <= 0 || v > 1 {
		t.Errorf("speed ratio = %v (present %v)", v, ok)
	}
	if v, ok := sample(t, c, "jetson_fan_rpm", map[string]string{"fan": "pwmfan"}); !ok || v <= 0 {
		t.Errorf("rpm = %v (present %v)", v, ok)
	}
}

func TestFanAbsentWithoutHwmon(t *testing.T) {
	c := newTestCollector(t, synthetic, nil)
	if n := count(t, c, "jetson_fan_speed_ratio"); n != 0 {
		t.Errorf("%d fan series on a board without pwmfan", n)
	}
}
