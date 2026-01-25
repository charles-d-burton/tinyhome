package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalLightConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("light_dev", "Light")
	cfg := NewLightConfig("light_1", "Light", "light/cmd", "light/state", device)
	cfg.BrightnessCommandTopic = "bri_cmd"
	cfg.BrightnessScale = 255
	cfg.BrightnessStateTopic = "bri_state"
	cfg.ColorMode = true
	cfg.ColorTempCommandTopic = "ct_cmd"
	cfg.ColorTempStateTopic = "ct_state"
	cfg.EffectCommandTopic = "fx_cmd"
	cfg.EffectStateTopic = "fx_state"
	cfg.HsCommandTopic = "hs_cmd"
	cfg.HsStateTopic = "hs_state"
	cfg.OnCommandType = "first"
	cfg.PayloadOff = "OFF"
	cfg.PayloadOn = "ON"
	cfg.RgbCommandTopic = "rgb_cmd"
	cfg.RgbStateTopic = "rgb_state"
	cfg.XyCommandTopic = "xy_cmd"
	cfg.XyStateTopic = "xy_state"
	cfg.WhiteCommandTopic = "white_cmd"
	cfg.Optimistic = true
	cfg.Retain = true

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"cmd_t\"", "\"light/cmd\""},
		{"\"stat_t\"", "\"light/state\""},
		{"\"bri_cmd_t\"", "\"bri_cmd\""},
		{"\"bri_stat_t\"", "\"bri_state\""},
		{"\"clr_temp_cmd_t\"", "\"ct_cmd\""},
		{"\"clr_temp_stat_t\"", "\"ct_state\""},
		{"\"fx_cmd_t\"", "\"fx_cmd\""},
		{"\"fx_stat_t\"", "\"fx_state\""},
		{"\"hs_cmd_t\"", "\"hs_cmd\""},
		{"\"hs_stat_t\"", "\"hs_state\""},
		{"\"on_cmd_type\"", "\"first\""},
		{"\"pl_off\"", "\"OFF\""},
		{"\"pl_on\"", "\"ON\""},
		{"\"rgb_cmd_t\"", "\"rgb_cmd\""},
		{"\"rgb_stat_t\"", "\"rgb_state\""},
		{"\"xy_cmd_t\"", "\"xy_cmd\""},
		{"\"xy_stat_t\"", "\"xy_state\""},
		{"\"whit_cmd_t\"", "\"white_cmd\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}

	if !strings.Contains(s, "\"bri_scl\":255") {
		t.Errorf("marshaled data missing or incorrect bri_scl: %s", s)
	}
	if !strings.Contains(s, "\"clrm\":true") {
		t.Errorf("marshaled data missing or incorrect clrm: %s", s)
	}
	if !strings.Contains(s, "\"opt\":true") {
		t.Errorf("marshaled data missing or incorrect opt: %s", s)
	}
	if !strings.Contains(s, "\"ret\":true") {
		t.Errorf("marshaled data missing or incorrect ret: %s", s)
	}
}
