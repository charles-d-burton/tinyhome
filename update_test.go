package tinyhome

import "testing"

func TestMarshalUpdateConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("update_dev", "Update")
	cfg := NewUpdateConfig("update_1", "Update", "update/state", "update/latest", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "latest_ver_t") {
		t.Errorf("missing update fields: %s", s)
	}
}
