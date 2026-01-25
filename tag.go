package tinyhome

// TagConfig is the configuration for a tag scanner.
// Source: https://www.home-assistant.io/integrations/tag/
//go:generate go run github.com/json-iterator/tinygo/gen
type TagConfig struct {
	Topic         string `json:"t,omitempty"`
	ValueTemplate string `json:"val_tpl,omitempty"`
	Device        Device `json:"dev,omitempty"`
}
