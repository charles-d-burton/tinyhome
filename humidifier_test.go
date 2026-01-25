package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalHumidifierConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("humid_dev", "Humidifier")
	cfg := NewHumidifierConfig("humid_1", "Humidifier", "cmd", "set", "state", device)
	cfg.ModeCommandTopic = "mode_cmd"
	cfg.ModeStateTopic = "mode_state"
	cfg.MinHumidity = 30
	cfg.MaxHumidity = 70
	cfg.PayloadOff = "OFF"
	cfg.PayloadOn = "ON"
	cfg.StateOff = "off"
	cfg.StateOn = "on"

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"cmd_t\"", "\"cmd\""},
		{"\"tar_hum_cmd_t\"", "\"set\""},
		{"\"tar_hum_stat_t\"", "\"state\""},
		{"\"mode_cmd_t\"", "\"mode_cmd\""},
		{"\"mode_stat_t\"", "\"mode_state\""},
		{"\"pl_off\"", "\"OFF\""},
		{"\"pl_on\"", "\"ON\""},
		{"\"stat_off\"", "\"off\""},
		{"\"stat_on\"", "\"on\""},
	}
	
	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
	
	if !strings.Contains(s, "\"min_hum\":30") {
		t.Errorf("marshaled data missing or incorrect min_hum: %s", s)
	}
	if !strings.Contains(s, "\"max_hum\":70") {
		t.Errorf("marshaled data missing or incorrect max_hum: %s", s)
	}
}
