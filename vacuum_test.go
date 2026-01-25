package tinyhome

import "testing"

func TestMarshalVacuumConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("vac_dev", "Vacuum")
	cfg := NewVacuumConfig("vac_1", "Vacuum", "vac/cmd", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing vacuum fields: %s", s)
	}
}
