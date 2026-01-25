package tinyhome

import "testing"

func TestMarshalValveConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("valve_dev", "Valve")
	cfg := NewValveConfig("valve_1", "Valve", "valve/cmd", "valve/state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") || !contains(s, "stat_t") {
		t.Errorf("missing valve fields: %s", s)
	}
}
