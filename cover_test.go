package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalCoverConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"cover_device"},
		Name:        "Test Cover Device",
	}
	cover := NewCoverConfig("cover_1", "My Cover", "home/cover/set", device)
	cover.PayloadOpen = "OPEN"
	cover.PayloadClose = "CLOSE"
	cover.PayloadStop = "STOP"
	cover.StateTopic = "home/cover/state"
	cover.StateOpen = "open"
	cover.StateClosed = "closed"
	cover.StateStopped = "stopped"
	cover.PositionTopic = "home/cover/pos"
	cover.SetPositionTopic = "home/cover/pos/set"
	cover.TiltCommandTopic = "home/cover/tilt/set"
	cover.TiltStatusTopic = "home/cover/tilt/state"
	cover.Optimistic = true
	cover.Retain = true

	data, err := MarshalConfig(cover)
	if err != nil {
		t.Fatalf("failed to marshal cover: %v", err)
	}

	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"uniq_id\"", "\"cover_1\""},
		{"\"name\"", "\"My Cover\""},
		{"\"cmd_t\"", "\"home/cover/set\""},
		{"\"pl_open\"", "\"OPEN\""},
		{"\"pl_cls\"", "\"CLOSE\""},
		{"\"pl_stop\"", "\"STOP\""},
		{"\"stat_t\"", "\"home/cover/state\""},
		{"\"state_open\"", "\"open\""},
		{"\"state_closed\"", "\"closed\""},
		{"\"state_stopped\"", "\"stopped\""},
		{"\"pos_t\"", "\"home/cover/pos\""},
		{"\"set_pos_t\"", "\"home/cover/pos/set\""},
		{"\"tilt_cmd_t\"", "\"home/cover/tilt/set\""},
		{"\"tilt_stat_t\"", "\"home/cover/tilt/state\""},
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
