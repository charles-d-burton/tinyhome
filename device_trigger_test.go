package tinyhome

import "testing"

func TestMarshalDeviceTriggerConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("trig_dev", "Trigger")
	cfg := NewDeviceTriggerConfig("button", "button_1", "press", "topic", "payload", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "atype") || !contains(s, "stype") || !contains(s, "pl") {
		t.Errorf("missing trigger fields: %s", s)
	}
}
