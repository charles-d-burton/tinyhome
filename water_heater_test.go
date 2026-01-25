package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalWaterHeaterConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("wh_dev", "WaterHeater")
	cfg := NewWaterHeaterConfig("wh_1", "WaterHeater", "wh/temp/set", "wh/temp/current", device)
	cfg.ModeCommandTopic = "mode_cmd"
	cfg.ModeStateTopic = "mode_state"
	cfg.PowerCommandTopic = "pow_cmd"
	cfg.PowerStateTopic = "pow_state"
	cfg.TemperatureStateTopic = "temp_state"
	cfg.CurrentTemperatureTemplate = "{{ val }}"
	cfg.MinTemp = 40
	cfg.MaxTemp = 60
	cfg.Precision = 0.5
	cfg.TemperatureUnit = "C"
	cfg.Modes = []string{"eco", "performance"}

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"temp_cmd_t\"", "\"wh/temp/set\""},
		{"\"curr_temp_t\"", "\"wh/temp/current\""},
		{"\"mode_cmd_t\"", "\"mode_cmd\""},
		{"\"mode_stat_t\"", "\"mode_state\""},
		{"\"pow_cmd_t\"", "\"pow_cmd\""},
		{"\"pow_stat_t\"", "\"pow_state\""},
		{"\"temp_stat_t\"", "\"temp_state\""},
		{"\"curr_temp_tpl\"", "\"{{ val }}\""},
		{"\"temp_unit\"", "\"C\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
	
	if !strings.Contains(s, "\"temp_min\":40") {
		t.Errorf("marshaled data missing or incorrect temp_min: %s", s)
	}
	if !strings.Contains(s, "\"temp_max\":60") {
		t.Errorf("marshaled data missing or incorrect temp_max: %s", s)
	}
	if !strings.Contains(s, "\"precision\":0.5") {
		t.Errorf("marshaled data missing or incorrect precision: %s", s)
	}
}
