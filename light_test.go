package tinyhome

import "testing"

func TestMarshalLightConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("light_dev", "Light")
	cfg := NewLightConfig("light_1", "Light", "light/cmd", "light/state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing light fields: %s", s)
	}
}
