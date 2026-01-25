package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalClimateConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"climate_device"},
		Name:        "Test Climate Device",
	}
	
	// Create a fully populated configuration
	climate := NewClimateConfig("climate_1", "My Climate", "home/climate/temp/set", "home/climate/temp/state", device)
	climate.ActionTopic = "home/climate/action"
	climate.ActionTemplate = "{{ value_json.action }}"
	climate.AvailabilityMode = "all"
	climate.CurrentHumidityTopic = "home/climate/humidity"
	climate.CurrentHumidityTemplate = "{{ value_json.hum }}"
	climate.CurrentTemperatureTopic = "home/climate/current_temp"
	climate.CurrentTemperatureTemplate = "{{ value_json.temp }}"
	climate.MaxTemp = 30.0
	climate.MinTemp = 16.0
	climate.ModeCommandTopic = "home/climate/mode/set"
	climate.ModeStateTopic = "home/climate/mode/state"
	climate.PresetModeCommandTopic = "home/climate/preset/set"
	climate.PresetModeStateTopic = "home/climate/preset/state"
	climate.Retain = true
	climate.TemperatureUnit = "C"
	climate.FanModeCommandTopic = "home/climate/fan/set"
	climate.FanModeStateTopic = "home/climate/fan/state"
	climate.SwingModeCommandTopic = "home/climate/swing/set"
	climate.SwingModeStateTopic = "home/climate/swing/state"
	climate.Precision = 0.5
	climate.TempStep = 0.5
	climate.Optimistic = true

	data, err := MarshalConfig(climate)
	if err != nil {
		t.Fatalf("failed to marshal climate: %v", err)
	}

	s := string(data)

	// Helper to check for key-value pairs in JSON string
	// specific checks for float values to avoid formatting issues
	checks := []struct {
		key   string
		value string
	}{
		{"\"uniq_id\"", "\"climate_1\""},
		{"\"name\"", "\"My Climate\""},
		{"\"temp_cmd_t\"", "\"home/climate/temp/set\""},
		{"\"temp_stat_t\"", "\"home/climate/temp/state\""},
		{"\"act_t\"", "\"home/climate/action\""},
		{"\"act_tpl\"", "\"{{ value_json.action }}\""},
		{"\"avty_mode\"", "\"all\""},
		{"\"curr_hum_t\"", "\"home/climate/humidity\""},
		{"\"curr_hum_tpl\"", "\"{{ value_json.hum }}\""},
		{"\"curr_temp_t\"", "\"home/climate/current_temp\""},
		{"\"curr_temp_tpl\"", "\"{{ value_json.temp }}\""},
		{"\"mode_cmd_t\"", "\"home/climate/mode/set\""},
		{"\"mode_stat_t\"", "\"home/climate/mode/state\""},
		{"\"pres_mode_cmd_t\"", "\"home/climate/preset/set\""},
		{"\"pres_mode_stat_t\"", "\"home/climate/preset/state\""},
		{"\"temp_unit\"", "\"C\""},
		{"\"fan_mode_cmd_t\"", "\"home/climate/fan/set\""},
		{"\"fan_mode_stat_t\"", "\"home/climate/fan/state\""},
		{"\"swing_mode_cmd_t\"", "\"home/climate/swing/set\""},
		{"\"swing_mode_stat_t\"", "\"home/climate/swing/state\""},
	}

	for _, check := range checks {
		if !contains(s, check.key) {
			t.Errorf("marshaled data missing key: %s", check.key)
		}
		// Simple containment check for value might be risky if value is a substring of another value,
		// but for these specific strings it should be safe enough for this test.
		// A better approach would be to unmarshal into a map, but we want to test the marshaling logic itself.
		// checking for "key":"value" pattern
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s. Got: %s", pattern, s)
		}
	}

	// Check non-string values
	if !strings.Contains(s, "\"temp_max\":30") {
		t.Errorf("marshaled data missing or incorrect temp_max: %s", s)
	}
	if !strings.Contains(s, "\"temp_min\":16") {
		t.Errorf("marshaled data missing or incorrect temp_min: %s", s)
	}
	if !strings.Contains(s, "\"ret\":true") {
		t.Errorf("marshaled data missing or incorrect ret: %s", s)
	}
	if !strings.Contains(s, "\"opt\":true") {
		t.Errorf("marshaled data missing or incorrect opt: %s", s)
	}
	if !strings.Contains(s, "\"precision\":0.5") {
		t.Errorf("marshaled data missing or incorrect precision: %s", s)
	}
	if !strings.Contains(s, "\"temp_step\":0.5") {
		t.Errorf("marshaled data missing or incorrect temp_step: %s", s)
	}
}
