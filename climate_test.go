package tinyhome

import "testing"

func TestMarshalClimateConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"climate_device"},
		Name:        "Test Climate Device",
	}
	climate := NewClimateConfig("climate_1", "My Climate", "home/climate/temp/set", "home/climate/temp/state", device)
	climate.ModeCommandTopic = "home/climate/mode/set"
	climate.MinTemp = 18.0
	climate.MaxTemp = 28.5

	data, err := MarshalConfig(climate)
	if err != nil {
		t.Fatalf("failed to marshal climate: %v", err)
	}

	s := string(data)
	if !contains(s, "temp_cmd_t") {
		t.Errorf("marshaled data missing 'temp_cmd_t': %s", s)
	}
	if !contains(s, "mode_cmd_t") {
		t.Errorf("marshaled data missing 'mode_cmd_t': %s", s)
	}
	if !contains(s, "temp_min") {
		t.Errorf("marshaled data missing 'temp_min': %s", s)
	}
}
