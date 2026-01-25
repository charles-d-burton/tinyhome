package tinyhome

// TagConfig is the configuration for a tag scanner.
// Source: https://www.home-assistant.io/integrations/tag/
//go:generate go run github.com/json-iterator/tinygo/gen
type TagConfig struct {
	Topic         string `json:"t,omitempty"`
	ValueTemplate string `json:"val_tpl,omitempty"`
			Device         Device `json:"dev,omitempty"`
		}
		
		// String returns the JSON representation of the configuration.
		func (c TagConfig) String() string {
			data, _ := MarshalConfig(c)
			return string(data)
		}
		
		// NewTagConfig creates a new TagConfig.
		
	func NewTagConfig(topic string, device Device) TagConfig {
		return TagConfig{
			Topic:  topic,
			Device: device,
		}
	}
	
