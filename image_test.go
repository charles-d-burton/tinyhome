package tinyhome

import "testing"

func TestMarshalImageConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("img_dev", "Image")
	cfg := NewImageConfig("img_1", "Image", "img/topic", device)
	cfg.ContentType = "image/jpeg"
	cfg.ImageURL = "http://example.com/image.jpg"
	cfg.UrlTopic = "img/url"

	data, _ := MarshalConfig(cfg)
	s := string(data)
	checks := []struct {
		key   string
		value string
	}{
		{"\"image_topic\"", "\"img/topic\""},
		{"\"cont_type\"", "\"image/jpeg\""},
		{"\"image_url\"", "\"http://example.com/image.jpg\""},
		{"\"url_topic\"", "\"img/url\""},
	}

	for _, check := range checks {
		pattern := check.key + ":" + check.value
		if !contains(s, pattern) {
			t.Errorf("marshaled data missing pattern: %s", pattern)
		}
	}
}
