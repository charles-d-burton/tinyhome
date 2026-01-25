package tinyhome

import "testing"

func TestMarshalButtonConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("btn_dev", "Button")
	cfg := ButtonConfig{
		EntityConfig: EntityConfig{
			UniqueID: "btn_1",
			Device:   device,
		},
		CommandTopic: "btn/cmd",
	}
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing button fields: %s", s)
	}
}
