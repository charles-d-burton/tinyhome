package tinyhome

import "testing"

func TestMarshalCoverConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"cover_device"},
		Name:        "Test Cover Device",
	}
	cover := NewCoverConfig("cover_1", "My Cover", "home/cover/set", device)
	cover.PayloadOpen = "OPEN"
	cover.PayloadClose = "CLOSE"
	cover.StateTopic = "home/cover/state"

	data, err := MarshalConfig(cover)
	if err != nil {
		t.Fatalf("failed to marshal cover: %v", err)
	}

	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("marshaled data missing 'cmd_t': %s", s)
	}
	if !contains(s, "pl_open") {
		t.Errorf("marshaled data missing 'pl_open': %s", s)
	}
	if !contains(s, "pl_cls") {
		t.Errorf("marshaled data missing 'pl_cls': %s", s)
	}
}
