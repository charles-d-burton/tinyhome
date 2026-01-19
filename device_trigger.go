package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type DeviceTriggerConfig struct {
	AutomationType string `json:"atype,omitempty"`
	Payload        string `json:"pl,omitempty"`
	Topic          string `json:"t,omitempty"`
	Type           string `json:"type,omitempty"`
	SubType        string `json:"stype,omitempty"`
	Device         Device `json:"dev,omitempty"`
}
