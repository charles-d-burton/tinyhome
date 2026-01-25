package tinyhome

import "testing"

func TestMarshalDeviceTrackerConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"tracker_device"},
		Name:        "Test Tracker Device",
	}
	tracker := NewDeviceTrackerConfig("tracker_1", "My Tracker", "home/tracker/state", device)
	tracker.PayloadHome = "home"
	tracker.PayloadNotHome = "away"

	data, err := MarshalConfig(tracker)
	if err != nil {
		t.Fatalf("failed to marshal device tracker: %v", err)
	}

	s := string(data)
	if !contains(s, "stat_t") {
		t.Errorf("marshaled data missing 'stat_t': %s", s)
	}
	if !contains(s, "pl_home") {
		t.Errorf("marshaled data missing 'pl_home': %s", s)
	}
}
