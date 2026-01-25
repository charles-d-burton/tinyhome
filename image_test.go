package tinyhome

import "testing"

func TestMarshalImageConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("img_dev", "Image")
	cfg := NewImageConfig("img_1", "Image", "img/topic", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "image_topic") {
		t.Errorf("missing image fields: %s", s)
	}
}
