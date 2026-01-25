package tinyhome

// CameraConfig is the configuration for a camera.
// Source: https://www.home-assistant.io/integrations/camera.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type CameraConfig struct {

	EntityConfig

	Topic         string `json:"t,omitempty"`

	ImageEncoding string `json:"image_encoding,omitempty"`

}

// String returns the JSON representation of the configuration.
func (c CameraConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewCameraConfig creates a new CameraConfig with basic fields.
func NewCameraConfig(uniqueID, name, topic string, device Device) CameraConfig {
	return CameraConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		Topic: topic,
	}
}
