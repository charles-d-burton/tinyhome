package tinyhome

import "testing"

func TestMarshalEventConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("event_dev", "Event")
	cfg := NewEventConfig("event_1", "Event", "state", []string{"press", "release"}, device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "event_types") || !contains(s, "press") {
		t.Errorf("missing event fields: %s", s)
	}
}
