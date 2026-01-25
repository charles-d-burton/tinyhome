package tinyhome

// DeviceTrackerConfig is the configuration for a device tracker.
// Source: https://www.home-assistant.io/integrations/device_tracker.mqtt/
//go:generate go run github.com/json-iterator/tinygo/gen
type DeviceTrackerConfig struct {
	EntityConfig
	PayloadHome        string `json:"pl_home,omitempty"`
	PayloadNotHome     string `json:"pl_not_home,omitempty"`
	SourceType         string `json:"source_type,omitempty"` // "gps", "router", "bluetooth", or "bluetooth_le"
	JsonAttributesTopic string `json:"json_attr_t,omitempty"`
	GpsAccuracy        int    `json:"gps_accuracy,omitempty"`
}
