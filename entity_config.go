package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type EntityConfig struct {
	AvailabilityTopic      string `json:"avty_t,omitempty"`
	Device                 Device `json:"dev,omitempty"`
	DeviceClass            string `json:"dev_cla,omitempty"`
	EnabledByDefault       bool   `json:"en,omitempty"`
	Encoding               string `json:"e,omitempty"`
	EntityCategory         string `json:"ent_cat,omitempty"`
	Icon                   string `json:"ic,omitempty"`
	Name                   string `json:"name,omitempty"`
	ObjectID               string `json:"obj_id,omitempty"`
	StateTopic             string `json:"stat_t,omitempty"`
	UniqueID               string `json:"uniq_id,omitempty"`
	ValueTemplate          string `json:"val_tpl,omitempty"`
	PayloadAvailable       string `json:"pl_avail,omitempty"`
	PayloadNotAvailable    string `json:"pl_not_avail,omitempty"`
	JsonAttributesTopic    string `json:"json_attr_t,omitempty"`
	JsonAttributesTemplate string `json:"json_attr_tpl,omitempty"`
}
