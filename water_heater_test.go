package tinyhome

import "testing"

func TestMarshalWaterHeaterConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("wh_dev", "WaterHeater")
	cfg := NewWaterHeaterConfig("wh_1", "WaterHeater", "wh/temp/set", "wh/temp/current", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "temp_cmd_t") || !contains(s, "curr_temp_t") {
		t.Errorf("missing water heater fields: %s", s)
	}
}
