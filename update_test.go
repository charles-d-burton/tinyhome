package tinyhome

import "testing"

func TestMarshalUpdateConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("update_dev", "Update")
	cfg := NewUpdateConfig("update_1", "Update", "update/state", "update/latest", device)
	cfg.CommandTopic = "update/cmd"
	cfg.LatestVersionTemplate = "{{ value_json.ver }}"
	cfg.PayloadInstall = "INSTALL"
	cfg.Title = "New Update"
	cfg.ReleaseSummary = "Summary"
	cfg.EntityPicture = "http://example.com/pic.jpg"

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"stat_t\"", "\"update/state\""},
		{"\"latest_ver_t\"", "\"update/latest\""},
		{"\"cmd_t\"", "\"update/cmd\""},
		{"\"latest_ver_tpl\"", "\"{{ value_json.ver }}\""},
		{"\"pl_install\"", "\"INSTALL\""},
		{"\"title\"", "\"New Update\""},
		{"\"rel_s\"", "\"Summary\""},
		{"\"ent_pic\"", "\"http://example.com/pic.jpg\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
}
