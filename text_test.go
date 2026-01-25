package tinyhome

import "testing"

func TestMarshalTextConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("text_dev", "Text")
	cfg := NewTextConfig("text_1", "Text", "text/cmd", "text/state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing text fields: %s", s)
	}
}
