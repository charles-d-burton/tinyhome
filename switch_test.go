package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalSwitchConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("switch_dev", "Switch")
	cfg := NewSwitchConfig("switch_1", "Switch", "switch/state", "switch/cmd", device)
	cfg.PayloadOff = "OFF"
	cfg.PayloadOn = "ON"
	cfg.StateOff = "off"
	cfg.StateOn = "on"
	cfg.Optimistic = true
	cfg.Retain = true

	data, _ := MarshalConfig(cfg)
	s := string(data)
	
	if !contains(s, `"cmd_t":"switch/cmd"`) {
		t.Errorf("marshaled data missing cmd_t")
	}
	if !contains(s, `"stat_t":"switch/state"`) {
		t.Errorf("marshaled data missing stat_t")
	}
	if !contains(s, `"pl_off":"OFF"`) {
		t.Errorf("marshaled data missing pl_off")
	}
	if !contains(s, `"pl_on":"ON"`) {
		t.Errorf("marshaled data missing pl_on")
	}
	if !contains(s, `"stat_off":"off"`) {
		t.Errorf("marshaled data missing stat_off")
	}
	if !contains(s, `"stat_on":"on"`) {
		t.Errorf("marshaled data missing stat_on")
	}
	
	if !strings.Contains(s, `"opt":true`) {
		t.Errorf("marshaled data missing or incorrect opt: %s", s)
	}
	if !strings.Contains(s, `"ret":true`) {
		t.Errorf("marshaled data missing or incorrect ret: %s", s)
	}
}