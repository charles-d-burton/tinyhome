package tinyhome

import "testing"

func TestMarshalVacuumConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("vac_dev", "Vacuum")
	cfg := NewVacuumConfig("vac_1", "Vacuum", "vac/cmd", device)
	cfg.BatteryLevelTopic = "bat_topic"
	cfg.BatteryLevelTemplate = "{{ val }}"
	cfg.ChargingTopic = "chrg_topic"
	cfg.ChargingTemplate = "{{ chrg }}"
	cfg.CleaningTopic = "cln_topic"
	cfg.CleaningTemplate = "{{ cln }}"
	cfg.DockedTopic = "dock_topic"
	cfg.DockedTemplate = "{{ dock }}"
	cfg.ErrorTopic = "err_topic"
	cfg.ErrorTemplate = "{{ err }}"
	cfg.FanSpeedTopic = "fan_topic"
	cfg.FanSpeedTemplate = "{{ fan }}"
	cfg.FanSpeedList = []string{"min", "max"}
	cfg.PayloadCleanSpot = "SPOT"
	cfg.PayloadLocate = "LOCATE"
	cfg.PayloadReturnToBase = "RETURN"
	cfg.PayloadStart = "START"
	cfg.PayloadStop = "STOP"
	cfg.PayloadPause = "PAUSE"
	cfg.PayloadTurnOn = "ON"
	cfg.PayloadTurnOff = "OFF"
	cfg.SendCommandTopic = "send_cmd"
	cfg.SetFanSpeedTopic = "set_fan"
	cfg.SupportedFeatures = []string{"start", "stop"}

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"cmd_t\"", "\"vac/cmd\""},
		{"\"bat_lev_t\"", "\"bat_topic\""},
		{"\"bat_lev_tpl\"", "\"{{ val }}\""},
		{"\"chrg_t\"", "\"chrg_topic\""},
		{"\"chrg_tpl\"", "\"{{ chrg }}\""},
		{"\"cln_t\"", "\"cln_topic\""},
		{"\"cln_tpl\"", "\"{{ cln }}\""},
		{"\"dock_t\"", "\"dock_topic\""},
		{"\"dock_tpl\"", "\"{{ dock }}\""},
		{"\"err_t\"", "\"err_topic\""},
		{"\"err_tpl\"", "\"{{ err }}\""},
		{"\"fanspd_t\"", "\"fan_topic\""},
		{"\"fanspd_tpl\"", "\"{{ fan }}\""},
		{"\"pl_cln_spot\"", "\"SPOT\""},
		{"\"pl_loc\"", "\"LOCATE\""},
		{"\"pl_ret\"", "\"RETURN\""},
		{"\"pl_strt\"", "\"START\""},
		{"\"pl_stop\"", "\"STOP\""},
		{"\"pl_paus\"", "\"PAUSE\""},
		{"\"pl_on\"", "\"ON\""},
		{"\"pl_off\"", "\"OFF\""},
		{"\"send_cmd_t\"", "\"send_cmd\""},
		{"\"set_fanspd_t\"", "\"set_fan\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
}
