package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalDeviceTrackerConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"tracker_device"},
		Name:        "Test Tracker Device",
	}
	tracker := NewDeviceTrackerConfig("tracker_1", "My Tracker", "home/tracker/state", device)
	tracker.PayloadHome = "home"
	tracker.PayloadNotHome = "away"
	tracker.SourceType = "gps"
	tracker.JsonAttributesTopic = "home/tracker/attrs"
	tracker.GpsAccuracy = 10

	data, err := MarshalConfig(tracker)
	if err != nil {
		t.Fatalf("failed to marshal device tracker: %v", err)
	}

	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"uniq_id\"", "\"tracker_1\""},
		{"\"name\"", "\"My Tracker\""},
		{"\"stat_t\"", "\"home/tracker/state\""},
		{"\"pl_home\"", "\"home\""},
		{"\"pl_not_home\"", "\"away\""},
		{"\"source_type\"", "\"gps\""},
		{"\"json_attr_t\"", "\"home/tracker/attrs\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
	
	if !strings.Contains(s, "\"gps_accuracy\":10") {
		t.Errorf("marshaled data missing or incorrect gps_accuracy: %s", s)
	}
}
