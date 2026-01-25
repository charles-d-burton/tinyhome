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
	// Check for specific camera fields
	if !contains(s, "\"t\"") {
		t.Errorf("marshaled data missing 't': %s", s)
	}
	if !contains(s, "image_encoding") {
		t.Errorf("marshaled data missing 'image_encoding': %s", s)
	}
	if !contains(s, "b64") {
		t.Errorf("marshaled data missing 'b64' value: %s", s)
	}
}
