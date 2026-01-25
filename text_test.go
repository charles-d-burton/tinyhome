package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalTextConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("text_dev", "Text")
	cfg := NewTextConfig("text_1", "Text", "text/cmd", "text/state", device)
	cfg.CommandTemplate = "{{ value }}"
	cfg.Min = 5
	cfg.Max = 50
	cfg.Mode = "text"
	cfg.Pattern = "[a-z]+"

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"cmd_t\"", "\"text/cmd\""},
		{"\"stat_t\"", "\"text/state\""},
		{"\"cmd_tpl\"", "\"{{ value }}\""},
		{"\"mode\"", "\"text\""},
		{"\"pattern\"", "\"[a-z]+\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
	
	if !strings.Contains(s, "\"min\":5") {
		t.Errorf("marshaled data missing or incorrect min: %s", s)
	}
	if !strings.Contains(s, "\"max\":50") {
		t.Errorf("marshaled data missing or incorrect max: %s", s)
	}
}
