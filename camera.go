package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type CameraConfig struct {

	EntityConfig

	Topic         string `json:"t,omitempty"`

	ImageEncoding string `json:"image_encoding,omitempty"`

}
