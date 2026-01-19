package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type TagConfig struct {
	Topic         string `json:"topic,omitempty"`
	ValueTemplate string `json:"val_tpl,omitempty"` // Note: documentation says value_template, need to confirm abbrev. Assuming standard abbreviations apply.
	Device        Device `json:"dev,omitempty"`
}
