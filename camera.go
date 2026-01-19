package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type CameraConfig struct {
	EntityConfig
	Topic         string `json:"topic,omitempty"`          // The MQTT topic to subscribe to for the image.
	ImageEncoding string `json:"image_encoding,omitempty"` // "b64" or empty for raw binary.
}