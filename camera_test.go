package tinyhome

import "testing"

func TestMarshalCameraConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"cam_device"},
		Name:        "Test Camera Device",
	}
	camera := NewCameraConfig("cam_1", "My Camera", "camera/topic", device)
	camera.ImageEncoding = "b64"

	data, err := MarshalConfig(camera)
	if err != nil {
		t.Fatalf("failed to marshal camera: %v", err)
	}

	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"uniq_id\"", "\"cam_1\""},
		{"\"name\"", "\"My Camera\""},
		{"\"t\"", "\"camera/topic\""},
		{"\"image_encoding\"", "\"b64\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
}
