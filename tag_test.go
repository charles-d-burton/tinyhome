package tinyhome

import "testing"

func TestMarshalTagConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("tag_dev", "TagScanner")
	cfg := NewTagConfig("tag/scanned", device)
	cfg.ValueTemplate = "{{ value_json.tag }}"

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"t\"", "\"tag/scanned\""},
		{"\"val_tpl\"", "\"{{ value_json.tag }}\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
}
