package tinyhome

import "testing"

func TestMarshalHumidifierConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("humid_dev", "Humidifier")
	cfg := NewHumidifierConfig("humid_1", "Humidifier", "cmd", "set", "state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "tar_hum_cmd_t") || !contains(s, "tar_hum_stat_t") {
		t.Errorf("missing humidifier fields: %s", s)
	}
}
