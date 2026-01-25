package tinyhome

import "testing"

func TestMarshalNotifyConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("notify_dev", "Notify")
	cfg := NewNotifyConfig("notify_1", "Notify", "notify/cmd", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing notify fields: %s", s)
	}
}
