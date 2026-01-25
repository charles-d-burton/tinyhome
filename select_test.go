package tinyhome

import "testing"

func TestMarshalSelectConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("select_dev", "Select")
	cfg := NewSelectConfig("select_1", "Select", "select/cmd", "select/state", []string{"opt1", "opt2"}, device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "ops") || !contains(s, "opt1") {
		t.Errorf("missing select fields: %s", s)
	}
}
