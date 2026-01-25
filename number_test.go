package tinyhome

import "testing"

func TestMarshalNumberConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("num_dev", "Number")
	cfg := NumberConfig{
		EntityConfig: EntityConfig{
			UniqueID: "num_1",
			Device:   device,
		},
		Min: 0,
		Max: 100,
	}
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "min") || !contains(s, "max") {
		t.Errorf("missing number fields: %s", s)
	}
}
