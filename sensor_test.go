package tinyhome

import (
	"strings"
	"testing"
)

func TestMarshalSensorConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"test_id"},
		Name:        "Test Device",
	}
	sensor := NewSensorConfig("test_sensor_123", "Test Sensor", "home/sensor/state", device)
	sensor.StateClass = StateClassMeasurement
	sensor.UnitOfMeasurement = UnitCelsius
	sensor.SuggestedDisplayPrecision = 1
	sensor.ExpireAfter = 60
	sensor.ForceUpdate = true

	data, err := MarshalConfig(sensor)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}

	s := string(data)
	
	if !contains(s, `"uniq_id":"test_sensor_123"`) {
		t.Errorf("marshaled data missing uniq_id")
	}
	if !contains(s, `"name":"Test Sensor"`) {
		t.Errorf("marshaled data missing name")
	}
	if !contains(s, `"stat_t":"home/sensor/state"`) {
		t.Errorf("marshaled data missing stat_t")
	}
	if !contains(s, `"stat_cla":"measurement"`) {
		t.Errorf("marshaled data missing stat_cla")
	}
	if !contains(s, `"unit_of_meas":"°C"`) {
		t.Errorf("marshaled data missing unit_of_meas")
	}
	
	if !strings.Contains(s, `"sug_dsp_prc":1`) {
		t.Errorf("marshaled data missing sug_dsp_prc")
	}
	if !strings.Contains(s, `"exp_aft":60`) {
		t.Errorf("marshaled data missing exp_aft")
	}
	if !strings.Contains(s, `"frc_upd":true`) {
		t.Errorf("marshaled data missing frc_upd")
	}

	// Verify String() method
	str := sensor.String()
	if !contains(str, `"name":"Test Sensor"`) {
		t.Errorf("String() representation missing name")
	}
}
