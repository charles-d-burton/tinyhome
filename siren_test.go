package tinyhome

import "testing"

func TestMarshalSirenConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("siren_dev", "Siren")
	cfg := NewSirenConfig("siren_1", "Siren", "siren/cmd", device)
	cfg.AvailableTones = []string{"alarm", "beep"}
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") || !contains(s, "av_tones") {
		t.Errorf("missing siren fields: %s", s)
	}
}
