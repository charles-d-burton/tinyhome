package tinyhome

import "testing"

func TestMarshalLockConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("lock_dev", "Lock")
	cfg := NewLockConfig("lock_1", "Lock", "lock/cmd", "lock/state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing lock fields: %s", s)
	}
}
