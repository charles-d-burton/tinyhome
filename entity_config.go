package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type EntityConfig struct {
	AvailabilityTopic   string `json:"avty_t,omitempty"`
	Device              Device `json:"dev,omitempty"`
	DeviceClass         string `json:"dev_cla,omitempty"`
	EnabledByDefault    bool   `json:"en_by_default,omitempty"`
	Encoding            string `json:"enc,omitempty"`
	EntityCategory      string `json:"ent_cat,omitempty"`
	Icon                string `json:"ic,omitempty"`
	Name                string `json:"name,omitempty"`
	ObjectID            string `json:"obj_id,omitempty"`
	StateTopic          string `json:"stat_t,omitempty"`
	UniqueID            string `json:"uniq_id,omitempty"`
	UnitOfMeasurement   string `json:"unit_of_meas,omitempty"`
	ValueTemplate       string `json:"val_tpl,omitempty"`
	PayloadAvailable    string `json:"pl_avail,omitempty"`
	PayloadNotAvailable string `json:"pl_not_avail,omitempty"`
}
