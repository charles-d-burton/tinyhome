package tinyhome

import "testing"

func TestMarshalTagConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("tag_dev", "TagScanner")
	cfg := NewTagConfig("tag/scanned", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "\"t\"") {
		t.Errorf("missing tag fields: %s", s)
	}
}
