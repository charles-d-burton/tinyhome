package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalFanConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("fan_dev", "Fan")
	cfg := NewFanConfig("fan_1", "Fan", "cmd", "state", device)
	cfg.PercentageCommandTopic = "pct_cmd"
	cfg.PercentageStateTopic = "pct_state"
	cfg.PresetModeCommandTopic = "pst_cmd"
	cfg.PresetModeStateTopic = "pst_state"
	cfg.OscillateCommandTopic = "osc_cmd"
	cfg.OscillateStateTopic = "osc_state"
	cfg.PayloadOff = "OFF"
	cfg.PayloadOn = "ON"
	cfg.PayloadOscillateOff = "OSC_OFF"
	cfg.PayloadOscillateOn = "OSC_ON"
	cfg.PayloadResetPercentage = "RESET"
	cfg.SpeedRangeMin = 1
	cfg.SpeedRangeMax = 100
	cfg.Optimistic = true
	cfg.Retain = true

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"cmd_t\"", "\"cmd\""},
		{"\"stat_t\"", "\"state\""},
		{"\"pct_cmd_t\"", "\"pct_cmd\""},
		{"\"pct_stat_t\"", "\"pct_state\""},
		{"\"pres_mode_cmd_t\"", "\"pst_cmd\""},
		{"\"pres_mode_stat_t\"", "\"pst_state\""},
		{"\"osc_cmd_t\"", "\"osc_cmd\""},
		{"\"osc_stat_t\"", "\"osc_state\""},
		{"\"pl_off\"", "\"OFF\""},
		{"\"pl_on\"", "\"ON\""},
		{"\"pl_osc_off\"", "\"OSC_OFF\""},
		{"\"pl_osc_on\"", "\"OSC_ON\""},
		{"\"pl_rst_pct\"", "\"RESET\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
	
	if !strings.Contains(s, "\"spd_rng_min\":1") {
		t.Errorf("marshaled data missing or incorrect spd_rng_min: %s", s)
	}
	if !strings.Contains(s, "\"spd_rng_max\":100") {
		t.Errorf("marshaled data missing or incorrect spd_rng_max: %s", s)
	}
	if !strings.Contains(s, "\"opt\":true") {
		t.Errorf("marshaled data missing or incorrect opt: %s", s)
	}
	if !strings.Contains(s, "\"ret\":true") {
		t.Errorf("marshaled data missing or incorrect ret: %s", s)
	}
}
