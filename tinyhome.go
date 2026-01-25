package tinyhome

import (
	"fmt"

	jsoniter "github.com/json-iterator/tinygo"
)

// DefaultDiscoveryPrefix is the default MQTT discovery prefix used by Home Assistant.
const DefaultDiscoveryPrefix = "homeassistant"

// Component types for Home Assistant
const (
	ComponentBinarySensor  = "binary_sensor"
	ComponentSensor        = "sensor"
	ComponentCamera        = "camera"
	ComponentSwitch        = "switch"
	ComponentButton        = "button"
	ComponentLight         = "light"
	ComponentCover         = "cover"
	ComponentClimate       = "climate"
	ComponentDeviceTracker = "device_tracker"
	ComponentDeviceTrigger = "device_automation"
	ComponentEvent         = "event"
	ComponentFan           = "fan"
	ComponentHumidifier    = "humidifier"
	ComponentImage         = "image"
	ComponentLawnMower     = "lawn_mower"
	ComponentLock          = "lock"
	ComponentNotify        = "notify"
	ComponentNumber        = "number"
	ComponentScene         = "scene"
	ComponentSelect        = "select"
	ComponentSiren         = "siren"
	ComponentTag           = "tag"
	ComponentText          = "text"
	ComponentUpdate        = "update"
	ComponentVacuum        = "vacuum"
	ComponentValve         = "valve"
	ComponentWaterHeater   = "water_heater"
)

// Device classes for entities
const (
	DeviceClassBattery          = "battery"
	DeviceClassCO               = "carbon_monoxide"
	DeviceClassCO2              = "carbon_dioxide"
	DeviceClassCurrent          = "current"
	DeviceClassEnergy           = "energy"
	DeviceClassFrequency        = "frequency"
	DeviceClassGas              = "gas"
	DeviceClassHumidity         = "humidity"
	DeviceClassIlluminance      = "illuminance"
	DeviceClassMonetary         = "monetary"
	DeviceClassNitrogenDioxide  = "nitrogen_dioxide"
	DeviceClassNitrogenMonoxide = "nitrogen_monoxide"
	DeviceClassNitrousOxide     = "nitrous_oxide"
	DeviceClassOzone            = "ozone"
	DeviceClassPM1              = "pm1"
	DeviceClassPM10             = "pm10"
	DeviceClassPM25             = "pm25"
	DeviceClassPower            = "power"
	DeviceClassPowerFactor      = "power_factor"
	DeviceClassPressure         = "pressure"
	DeviceClassSignalStrength   = "signal_strength"
	DeviceClassSulphurDioxide   = "sulphur_dioxide"
	DeviceClassTemperature      = "temperature"
	DeviceClassTimestamp        = "timestamp"
	DeviceClassVolatileOrganic  = "volatile_organic_compounds"
	DeviceClassVoltage          = "voltage"
)

// State classes for sensors
const (
	StateClassMeasurement     = "measurement"
	StateClassTotal           = "total"
	StateClassTotalIncreasing = "total_increasing"
)

// DiscoveryTopic returns the MQTT topic to publish a discovery configuration.
func DiscoveryTopic(prefix, component, objectID string) string {
	if prefix == "" {
		prefix = DefaultDiscoveryPrefix
	}
	return fmt.Sprintf("%s/%s/%s/config", prefix, component, objectID)
}

// MarshalConfig serializes the configuration to JSON using any.
func MarshalConfig(v any) ([]byte, error) {
	stream := jsoniter.NewStream()
	switch t := v.(type) {
	case SensorConfig:
		SensorConfig_json{}.Marshal(stream, t)
	case BinarySensorConfig:
		BinarySensorConfig_json{}.Marshal(stream, t)
	case CameraConfig:
		CameraConfig_json{}.Marshal(stream, t)
	case SwitchConfig:
		SwitchConfig_json{}.Marshal(stream, t)
	case CoverConfig:
		CoverConfig_json{}.Marshal(stream, t)
	case ClimateConfig:
		ClimateConfig_json{}.Marshal(stream, t)
	case DeviceTrackerConfig:
		DeviceTrackerConfig_json{}.Marshal(stream, t)
	case DeviceTriggerConfig:
		DeviceTriggerConfig_json{}.Marshal(stream, t)
	case EventConfig:
		EventConfig_json{}.Marshal(stream, t)
	case FanConfig:
		FanConfig_json{}.Marshal(stream, t)
	case HumidifierConfig:
		HumidifierConfig_json{}.Marshal(stream, t)
	case ImageConfig:
		ImageConfig_json{}.Marshal(stream, t)
	case LawnMowerConfig:
		LawnMowerConfig_json{}.Marshal(stream, t)
	case LightConfig:
		LightConfig_json{}.Marshal(stream, t)
	case LockConfig:
		LockConfig_json{}.Marshal(stream, t)
	case NotifyConfig:
		NotifyConfig_json{}.Marshal(stream, t)
	case SceneConfig:
		SceneConfig_json{}.Marshal(stream, t)
	case SelectConfig:
		SelectConfig_json{}.Marshal(stream, t)
	case SirenConfig:
		SirenConfig_json{}.Marshal(stream, t)
	case TagConfig:
		TagConfig_json{}.Marshal(stream, t)
	case TextConfig:
		TextConfig_json{}.Marshal(stream, t)
	case UpdateConfig:
		UpdateConfig_json{}.Marshal(stream, t)
	case VacuumConfig:
		VacuumConfig_json{}.Marshal(stream, t)
	case ValveConfig:
		ValveConfig_json{}.Marshal(stream, t)
	case WaterHeaterConfig:
		WaterHeaterConfig_json{}.Marshal(stream, t)
	case ButtonConfig:
		ButtonConfig_json{}.Marshal(stream, t)
	case NumberConfig:
		NumberConfig_json{}.Marshal(stream, t)
	case Device:
		Device_json{}.Marshal(stream, t)
	case EntityConfig:
		EntityConfig_json{}.Marshal(stream, t)
	default:
		return nil, fmt.Errorf("unsupported type: %T", v)
	}
	if stream.Error != nil {
		return nil, stream.Error
	}
	return stream.Buffer(), nil
}

// MarshalState is a helper to marshal any data into JSON for state updates.
// Note: This only works for types that have generated adapters.
func MarshalState(v any) ([]byte, error) {
	return MarshalConfig(v)
}