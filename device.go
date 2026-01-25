package tinyhome

//go:generate go run github.com/json-iterator/tinygo/gen
type Device struct {
	Identifiers  []string `json:"ids,omitempty"`
	Name         string   `json:"name,omitempty"`
	Model        string   `json:"mdl,omitempty"`
	Manufacturer string   `json:"mf,omitempty"`
	SwVersion    string   `json:"sw,omitempty"`
	HWVersion    string   `json:"hw,omitempty"`
	ViaDevice    string   `json:"via_device,omitempty"`
}

// NewDevice creates a new Device with the given identifiers and name.
func NewDevice(id, name string) Device {
	return Device{
		Identifiers: []string{id},
		Name:        name,
	}
}
