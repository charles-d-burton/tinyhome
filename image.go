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

// String returns the JSON representation of the configuration.
func (c ImageConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewImageConfig creates a new ImageConfig.
func NewImageConfig(uniqueID, name, imageTopic string, device Device) ImageConfig {
	return ImageConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		ImageTopic: imageTopic,
	}
}
