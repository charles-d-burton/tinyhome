package tinyhome

// ImageConfig is the configuration for an image.
// Source: https://www.home-assistant.io/integrations/image.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type ImageConfig struct {
	EntityConfig
	ContentType string `json:"cont_type,omitempty"`
	ImageTopic  string `json:"image_topic,omitempty"`
	ImageURL    string `json:"image_url,omitempty"`
	UrlTopic    string `json:"url_topic,omitempty"`
}
