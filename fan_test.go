package tinyhome

import "testing"

func TestMarshalFanConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("fan_dev", "Fan")
	cfg := NewFanConfig("fan_1", "Fan", "cmd", "state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") || !contains(s, "stat_t") {
		t.Errorf("missing fan fields: %s", s)
	}
}
