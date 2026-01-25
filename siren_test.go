package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalSirenConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("siren_dev", "Siren")
	cfg := NewSirenConfig("siren_1", "Siren", "siren/cmd", device)
	cfg.AvailableTones = []string{"alarm", "beep"}
	cfg.Icon = "mdi:alert"
	cfg.Optimistic = true
	cfg.PayloadAvailable = "online"
	cfg.PayloadNotAvailable = "offline"
	cfg.PayloadOff = "OFF"
	cfg.PayloadOn = "ON"
	cfg.Retain = true
	cfg.StateOff = "off"
	cfg.StateOn = "on"
	cfg.StateTopic = "siren/state"
	cfg.SupportDuration = true
	cfg.SupportVolume = true

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"cmd_t\"", "\"siren/cmd\""},
		{"\"ic\"", "\"mdi:alert\""},
		{"\"pl_avail\"", "\"online\""},
		{"\"pl_not_avail\"", "\"offline\""},
		{"\"pl_off\"", "\"OFF\""},
		{"\"pl_on\"", "\"ON\""},
		{"\"stat_off\"", "\"off\""},
		{"\"stat_on\"", "\"on\""},
		{"\"stat_t\"", "\"siren/state\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
	
	if !strings.Contains(s, "\"av_tones\":[\"alarm\",\"beep\"]") {
		t.Errorf("marshaled data missing or incorrect av_tones: %s", s)
	}
	if !strings.Contains(s, "\"opt\":true") {
		t.Errorf("marshaled data missing or incorrect opt: %s", s)
	}
	if !strings.Contains(s, "\"ret\":true") {
		t.Errorf("marshaled data missing or incorrect ret: %s", s)
	}
	if !strings.Contains(s, "\"sup_dur\":true") {
		t.Errorf("marshaled data missing or incorrect sup_dur: %s", s)
	}
	if !strings.Contains(s, "\"sup_vol\":true") {
		t.Errorf("marshaled data missing or incorrect sup_vol: %s", s)
	}
}
