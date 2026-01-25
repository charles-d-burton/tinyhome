package tinyhome

// DeviceTriggerConfig is the configuration for a device trigger.
// Source: https://www.home-assistant.io/integrations/device_trigger.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type DeviceTriggerConfig struct {
	AutomationType string `json:"atype,omitempty"`
	Payload        string `json:"pl,omitempty"`
	Topic          string `json:"t,omitempty"`
	Type           string `json:"type,omitempty"`
	SubType        string `json:"stype,omitempty"`
	Device         Device `json:"dev,omitempty"`
}

// String returns the JSON representation of the configuration.
func (c DeviceTriggerConfig) String() string {
	data, _ := MarshalConfig(c)
	return string(data)
}

// NewDeviceTriggerConfig creates a new DeviceTriggerConfig.
func NewDeviceTriggerConfig(atype, subtype, triggerType, topic, payload string, device Device) DeviceTriggerConfig {
	return DeviceTriggerConfig{
		AutomationType: atype,
		SubType:        subtype,
		Type:           triggerType,
		Topic:          topic,
		Payload:        payload,
		Device:         device,
	}
}
