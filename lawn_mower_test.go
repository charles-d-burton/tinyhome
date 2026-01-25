package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalLawnMowerConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("mower_dev", "Mower")
	cfg := NewLawnMowerConfig("mower_1", "Mower", "mower/state", device)
	cfg.DockCommandTopic = "dock_cmd"
	cfg.PauseCommandTopic = "pause_cmd"
	cfg.StartMowingCommandTopic = "start_cmd"
	cfg.Optimistic = true
	cfg.Retain = true

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"act_stat_t\"", "\"mower/state\""},
		{"\"dock_cmd_t\"", "\"dock_cmd\""},
		{"\"pause_cmd_t\"", "\"pause_cmd\""},
		{"\"start_mow_cmd_t\"", "\"start_cmd\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
	
	if !strings.Contains(s, "\"opt\":true") {
		t.Errorf("marshaled data missing or incorrect opt: %s", s)
	}
	if !strings.Contains(s, "\"ret\":true") {
		t.Errorf("marshaled data missing or incorrect ret: %s", s)
	}
}
