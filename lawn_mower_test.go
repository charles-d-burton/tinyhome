package tinyhome

import "testing"

func TestMarshalLawnMowerConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("mower_dev", "Mower")
	cfg := NewLawnMowerConfig("mower_1", "Mower", "mower/state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "act_stat_t") {
		t.Errorf("missing mower fields: %s", s)
	}
}
