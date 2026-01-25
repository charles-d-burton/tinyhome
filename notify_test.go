package tinyhome

import "testing"

func TestMarshalNotifyConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("notify_dev", "Notify")
	cfg := NewNotifyConfig("notify_1", "Notify", "notify/cmd", device)
	
	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"cmd_t\"", "\"notify/cmd\""},
		{"\"uniq_id\"", "\"notify_1\""},
		{"\"name\"", "\"Notify\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
}
