package tinyhome

import "testing"

func TestMarshalSceneConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("scene_dev", "Scene")
	cfg := NewSceneConfig("scene_1", "Scene", "scene/cmd", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing scene fields: %s", s)
	}
}
