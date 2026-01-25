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

func TestMarshalCameraConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"cam_device"},
		Name:        "Test Camera Device",
	}
	camera := NewCameraConfig("cam_1", "My Camera", "camera/topic", device)
	camera.ImageEncoding = "b64"

	data, err := MarshalConfig(camera)
	if err != nil {
		t.Fatalf("failed to marshal camera: %v", err)
	}

	s := string(data)
	// Check for specific camera fields
	if !contains(s, "\"t\"") {
		t.Errorf("marshaled data missing 't': %s", s)
	}
	if !contains(s, "image_encoding") {
		t.Errorf("marshaled data missing 'image_encoding': %s", s)
	}
	if !contains(s, "b64") {
		t.Errorf("marshaled data missing 'b64' value: %s", s)
	}
}

func TestMarshalCoverConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"cover_device"},
		Name:        "Test Cover Device",
	}
	cover := NewCoverConfig("cover_1", "My Cover", "home/cover/set", device)
	cover.PayloadOpen = "OPEN"
	cover.PayloadClose = "CLOSE"
	cover.StateTopic = "home/cover/state"

	data, err := MarshalConfig(cover)
	if err != nil {
		t.Fatalf("failed to marshal cover: %v", err)
	}

	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("marshaled data missing 'cmd_t': %s", s)
	}
	if !contains(s, "pl_open") {
		t.Errorf("marshaled data missing 'pl_open': %s", s)
	}
	if !contains(s, "pl_cls") {
		t.Errorf("marshaled data missing 'pl_cls': %s", s)
	}
}

func TestMarshalClimateConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"climate_device"},
		Name:        "Test Climate Device",
	}
	climate := NewClimateConfig("climate_1", "My Climate", "home/climate/temp/set", "home/climate/temp/state", device)
	climate.ModeCommandTopic = "home/climate/mode/set"
	climate.MinTemp = 18.0
	climate.MaxTemp = 28.5

	data, err := MarshalConfig(climate)
	if err != nil {
		t.Fatalf("failed to marshal climate: %v", err)
	}

	s := string(data)
	if !contains(s, "temp_cmd_t") {
		t.Errorf("marshaled data missing 'temp_cmd_t': %s", s)
	}
	if !contains(s, "mode_cmd_t") {
		t.Errorf("marshaled data missing 'mode_cmd_t': %s", s)
	}
	if !contains(s, "temp_min") {
		t.Errorf("marshaled data missing 'temp_min': %s", s)
	}
}

func TestMarshalDeviceTrackerConfig(t *testing.T) {
	t.Parallel()
	device := Device{
		Identifiers: []string{"tracker_device"},
		Name:        "Test Tracker Device",
	}
	tracker := NewDeviceTrackerConfig("tracker_1", "My Tracker", "home/tracker/state", device)
	tracker.PayloadHome = "home"
	tracker.PayloadNotHome = "away"

	data, err := MarshalConfig(tracker)
	if err != nil {
		t.Fatalf("failed to marshal device tracker: %v", err)
	}

	s := string(data)
	if !contains(s, "stat_t") {
		t.Errorf("marshaled data missing 'stat_t': %s", s)
	}
	if !contains(s, "pl_home") {
		t.Errorf("marshaled data missing 'pl_home': %s", s)
	}
}

func TestMarshalHumidifierConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("humid_dev", "Humidifier")
	cfg := NewHumidifierConfig("humid_1", "Humidifier", "cmd", "set", "state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "tar_hum_cmd_t") || !contains(s, "tar_hum_stat_t") {
		t.Errorf("missing humidifier fields: %s", s)
	}
}

func TestMarshalFanConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("fan_dev", "Fan")
	cfg := NewFanConfig("fan_1", "Fan", "cmd", "state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") || !contains(s, "stat_t") {
		t.Errorf("missing fan fields: %s", s)
	}
}

func TestMarshalEventConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("event_dev", "Event")
	cfg := NewEventConfig("event_1", "Event", "state", []string{"press", "release"}, device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "event_types") || !contains(s, "press") {
		t.Errorf("missing event fields: %s", s)
	}
}

func TestMarshalDeviceTriggerConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("trig_dev", "Trigger")
	cfg := NewDeviceTriggerConfig("button", "button_1", "press", "topic", "payload", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "atype") || !contains(s, "stype") || !contains(s, "pl") {
		t.Errorf("missing trigger fields: %s", s)
	}
}

func TestMarshalImageConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("img_dev", "Image")
	cfg := NewImageConfig("img_1", "Image", "img/topic", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "image_topic") {
		t.Errorf("missing image fields: %s", s)
	}
}

func TestMarshalLawnMowerConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("mower_dev", "Mower")
	cfg := NewLawnMowerConfig("mower_1", "Mower", "mower/state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "act_stat_t") {
		t.Errorf("missing mower fields: %s", s)
	}
}

func TestMarshalLightConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("light_dev", "Light")
	cfg := NewLightConfig("light_1", "Light", "light/cmd", "light/state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing light fields: %s", s)
	}
}

func TestMarshalLockConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("lock_dev", "Lock")
	cfg := NewLockConfig("lock_1", "Lock", "lock/cmd", "lock/state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing lock fields: %s", s)
	}
}

func TestMarshalNotifyConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("notify_dev", "Notify")
	cfg := NewNotifyConfig("notify_1", "Notify", "notify/cmd", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing notify fields: %s", s)
	}
}

func TestMarshalSceneConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("scene_dev", "Scene")
	cfg := NewSceneConfig("scene_1", "Scene", "scene/cmd", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing scene fields: %s", s)
	}
}

func TestMarshalSelectConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("select_dev", "Select")
	cfg := NewSelectConfig("select_1", "Select", "select/cmd", "select/state", []string{"opt1", "opt2"}, device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "ops") || !contains(s, "opt1") {
		t.Errorf("missing select fields: %s", s)
	}
}

func TestMarshalSirenConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("siren_dev", "Siren")
	cfg := NewSirenConfig("siren_1", "Siren", "siren/cmd", device)
	cfg.AvailableTones = []string{"alarm", "beep"}
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") || !contains(s, "av_tones") {
		t.Errorf("missing siren fields: %s", s)
	}
}

func TestMarshalTagConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("tag_dev", "TagScanner")
	cfg := NewTagConfig("tag/scanned", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "\"t\"") {
		t.Errorf("missing tag fields: %s", s)
	}
}

func TestMarshalTextConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("text_dev", "Text")
	cfg := NewTextConfig("text_1", "Text", "text/cmd", "text/state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing text fields: %s", s)
	}
}

func TestMarshalUpdateConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("update_dev", "Update")
	cfg := NewUpdateConfig("update_1", "Update", "update/state", "update/latest", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "latest_ver_t") {
		t.Errorf("missing update fields: %s", s)
	}
}

func TestMarshalVacuumConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("vac_dev", "Vacuum")
	cfg := NewVacuumConfig("vac_1", "Vacuum", "vac/cmd", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing vacuum fields: %s", s)
	}
}

func TestMarshalValveConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("valve_dev", "Valve")
	cfg := NewValveConfig("valve_1", "Valve", "valve/cmd", "valve/state", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") || !contains(s, "stat_t") {
		t.Errorf("missing valve fields: %s", s)
	}
}

func TestMarshalWaterHeaterConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("wh_dev", "WaterHeater")
	cfg := NewWaterHeaterConfig("wh_1", "WaterHeater", "wh/temp/set", "wh/temp/current", device)
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "temp_cmd_t") || !contains(s, "curr_temp_t") {
		t.Errorf("missing water heater fields: %s", s)
	}
}

func TestMarshalButtonConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("btn_dev", "Button")
	cfg := ButtonConfig{
		EntityConfig: EntityConfig{
			UniqueID: "btn_1",
			Device:   device,
		},
		CommandTopic: "btn/cmd",
	}
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "cmd_t") {
		t.Errorf("missing button fields: %s", s)
	}
}

func TestMarshalNumberConfig(t *testing.T) {
	t.Parallel()
	device := NewDevice("num_dev", "Number")
	cfg := NumberConfig{
		EntityConfig: EntityConfig{
			UniqueID: "num_1",
			Device:   device,
		},
		Min: 0,
		Max: 100,
	}
	data, _ := MarshalConfig(cfg)
	s := string(data)
	if !contains(s, "min") || !contains(s, "max") {
		t.Errorf("missing number fields: %s", s)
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

func TestTopicBuilder(t *testing.T) {
	t.Parallel()
	tb := NewTopicBuilder("home", "living_room")

	expectedState := "home/living_room/temp/state"
	if got := tb.StateTopic("temp"); got != expectedState {
		t.Errorf("StateTopic: expected %s, got %s", expectedState, got)
	}

	expectedCmd := "home/living_room/light/set"
	if got := tb.CommandTopic("light"); got != expectedCmd {
		t.Errorf("CommandTopic: expected %s, got %s", expectedCmd, got)
	}

	expectedAvail := "home/living_room/status"
	if got := tb.AvailabilityTopic(); got != expectedAvail {
		t.Errorf("AvailabilityTopic: expected %s, got %s", expectedAvail, got)
	}
	
	expectedCustom := "home/living_room/camera/image"
	if got := tb.Topic("camera", "image"); got != expectedCustom {
		t.Errorf("Topic: expected %s, got %s", expectedCustom, got)
	}
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || find(s, substr))
}

func find(s, substr string) bool {
	for i := 0; i < len(s)-len(substr)+1; i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
