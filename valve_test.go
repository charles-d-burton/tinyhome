package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalValveConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("valve_dev", "Valve")
	cfg := NewValveConfig("valve_1", "Valve", "valve/cmd", "valve/state", device)
	cfg.PayloadClose = "CLOSE"
	cfg.PayloadOpen = "OPEN"
	cfg.PayloadStop = "STOP"
	cfg.PositionTopic = "pos_topic"
	cfg.SetPositionTopic = "set_pos_topic"
	cfg.StateClosed = "closed"
	cfg.StateClosing = "closing"
	cfg.StateOpen = "open"
	cfg.StateOpening = "opening"
	cfg.Optimistic = true
	cfg.Retain = true
	cfg.ReportsPosition = true

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"cmd_t\"", "\"valve/cmd\""},
		{"\"stat_t\"", "\"valve/state\""},
		{"\"pl_cls\"", "\"CLOSE\""},
		{"\"pl_open\"", "\"OPEN\""},
		{"\"pl_stop\"", "\"STOP\""},
		{"\"pos_t\"", "\"pos_topic\""},
		{"\"set_pos_t\"", "\"set_pos_topic\""},
		{"\"stat_closed\"", "\"closed\""},
		{"\"stat_closing\"", "\"closing\""},
		{"\"stat_open\"", "\"open\""},
		{"\"stat_opening\"", "\"opening\""},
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
	if !strings.Contains(s, "\"reports_position\":true") {
		t.Errorf("marshaled data missing or incorrect reports_position: %s", s)
	}
}
