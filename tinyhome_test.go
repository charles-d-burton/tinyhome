package tinyhome

import (
	"testing"
)

func TestDiscoveryTopic(t *testing.T) {
	t.Parallel()
	topic := DiscoveryTopic("", ComponentSensor, "my_sensor")
	expected := "homeassistant/sensor/my_sensor/config"
	if topic != expected {
		t.Errorf("expected %s, got %s", expected, topic)
	}
}

func TestMarshalConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"test_id"},
		Name:        "Test Device",
	}
	sensor := SensorConfig{
		EntityConfig: EntityConfig{
			Name:       "Test Sensor",
			UniqueID:          "test_sensor_123",
			StateTopic:        "home/sensor/state",
			Device:            device,
		},
		StateClass:        StateClassMeasurement,
		UnitOfMeasurement: UnitCelsius,
	}

	data, err := MarshalConfig(sensor)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	if len(data) == 0 {
		t.Error("marshaled data is empty")
	}

	// Basic check for some keys
	s := string(data)
	if !contains(s, "name") || !contains(s, "stat_t") || !contains(s, "dev") {
		t.Errorf("marshaled data missing expected keys: %s", s)
	}
}

func TestMarshalState(t *testing.T) {
	t.Parallel()
	device := NewDevice("id", "name")
	data, err := MarshalState(device)
	if err != nil {
		t.Fatalf("MarshalState failed: %v", err)
	}
	if !contains(string(data), "ids") {
		t.Error("MarshalState missing ids")
	}
}