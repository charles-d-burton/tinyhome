package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalLockConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("lock_dev", "Lock")
	cfg := NewLockConfig("lock_1", "Lock", "lock/cmd", "lock/state", device)
	cfg.PayloadLock = "LOCK"
	cfg.PayloadUnlock = "UNLOCK"
	cfg.PayloadOpen = "OPEN"
	cfg.StateLocked = "locked"
	cfg.StateUnlocked = "unlocked"
	cfg.StateLocking = "locking"
	cfg.StateUnlocking = "unlocking"
	cfg.StateJamming = "jamming"
	cfg.Optimistic = true
	cfg.Retain = true

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"cmd_t\"", "\"lock/cmd\""},
		{"\"stat_t\"", "\"lock/state\""},
		{"\"pl_lock\"", "\"LOCK\""},
		{"\"pl_unlk\"", "\"UNLOCK\""},
		{"\"pl_open\"", "\"OPEN\""},
		{"\"stat_locked\"", "\"locked\""},
		{"\"stat_unlocked\"", "\"unlocked\""},
		{"\"stat_locking\"", "\"locking\""},
		{"\"stat_unlocking\"", "\"unlocking\""},
		{"\"stat_jamming\"", "\"jamming\""},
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
