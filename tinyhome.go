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

// NewDevice creates a new Device with the given identifiers and name.
func NewDevice(id, name string) Device {
	return Device{
		Identifiers: []string{id},
		Name:        name,
	}
}

// NewSensorConfig creates a new SensorConfig with basic fields.
func NewSensorConfig(uniqueID, name, stateTopic string, device Device) SensorConfig {
	return SensorConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
	}
}

// NewBinarySensorConfig creates a new BinarySensorConfig with basic fields.
func NewBinarySensorConfig(uniqueID, name, stateTopic string, device Device) BinarySensorConfig {
	return BinarySensorConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
	}
}

// NewSwitchConfig creates a new SwitchConfig with basic fields.
func NewSwitchConfig(uniqueID, name, stateTopic, commandTopic string, device Device) SwitchConfig {
	return SwitchConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
	}
}

// NewCameraConfig creates a new CameraConfig with basic fields.
func NewCameraConfig(uniqueID, name, topic string, device Device) CameraConfig {
	return CameraConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		Topic: topic,
	}
}

// NewCoverConfig creates a new CoverConfig with basic fields.
func NewCoverConfig(uniqueID, name, commandTopic string, device Device) CoverConfig {
	return CoverConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic: commandTopic,
	}
}

// NewClimateConfig creates a new ClimateConfig with basic fields.
func NewClimateConfig(uniqueID, name, tempCmdTopic, tempStateTopic string, device Device) ClimateConfig {
	return ClimateConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		TemperatureCommandTopic: tempCmdTopic,
		TemperatureStateTopic:   tempStateTopic,
	}
}

// NewDeviceTrackerConfig creates a new DeviceTrackerConfig with basic fields.
func NewDeviceTrackerConfig(uniqueID, name, stateTopic string, device Device) DeviceTrackerConfig {
	return DeviceTrackerConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
	}
}

// NewEventConfig creates a new EventConfig.
func NewEventConfig(uniqueID, name, stateTopic string, eventTypes []string, device Device) EventConfig {
	return EventConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		EventTypes: eventTypes,
	}
}

// NewFanConfig creates a new FanConfig.
func NewFanConfig(uniqueID, name, commandTopic, stateTopic string, device Device) FanConfig {
	return FanConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
	}
}

// NewHumidifierConfig creates a new HumidifierConfig.
func NewHumidifierConfig(uniqueID, name, commandTopic, targetHumCmdTopic, targetHumStateTopic string, device Device) HumidifierConfig {
	return HumidifierConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic:               commandTopic,
		TargetHumidityCommandTopic: targetHumCmdTopic,
		TargetHumidityStateTopic:   targetHumStateTopic,
	}
}

// NewDeviceTriggerConfig creates a new DeviceTriggerConfig.
func NewDeviceTriggerConfig(atype, subtype, triggerType, topic, payload string, device Device) DeviceTriggerConfig {
	return DeviceTriggerConfig{
		AutomationType: atype,
		SubType:        subtype,
		Type:           triggerType,
		Topic:          topic,
		Payload:        payload,
		Device:         device,
	}
}

// NewImageConfig creates a new ImageConfig.
func NewImageConfig(uniqueID, name, imageTopic string, device Device) ImageConfig {
	return ImageConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		ImageTopic: imageTopic,
	}
}

// NewLawnMowerConfig creates a new LawnMowerConfig.
func NewLawnMowerConfig(uniqueID, name, activityTopic string, device Device) LawnMowerConfig {
	return LawnMowerConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		ActivityStateTopic: activityTopic,
	}
}

// NewLightConfig creates a new LightConfig.
func NewLightConfig(uniqueID, name, commandTopic, stateTopic string, device Device) LightConfig {
	return LightConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
	}
}

// NewLockConfig creates a new LockConfig.
func NewLockConfig(uniqueID, name, commandTopic, stateTopic string, device Device) LockConfig {
	return LockConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
	}
}

// NewNotifyConfig creates a new NotifyConfig.
func NewNotifyConfig(uniqueID, name, commandTopic string, device Device) NotifyConfig {
	return NotifyConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic: commandTopic,
	}
}

// NewSceneConfig creates a new SceneConfig.
func NewSceneConfig(uniqueID, name, commandTopic string, device Device) SceneConfig {
	return SceneConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic: commandTopic,
	}
}

// NewSelectConfig creates a new SelectConfig.
func NewSelectConfig(uniqueID, name, commandTopic, stateTopic string, options []string, device Device) SelectConfig {
	return SelectConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
		Options:      options,
	}
}

// NewSirenConfig creates a new SirenConfig.
func NewSirenConfig(uniqueID, name, commandTopic string, device Device) SirenConfig {
	return SirenConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic: commandTopic,
	}
}

// NewTagConfig creates a new TagConfig.
func NewTagConfig(topic string, device Device) TagConfig {
	return TagConfig{
		Topic:  topic,
		Device: device,
	}
}

// NewTextConfig creates a new TextConfig.
func NewTextConfig(uniqueID, name, commandTopic, stateTopic string, device Device) TextConfig {
	return TextConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
	}
}

// NewUpdateConfig creates a new UpdateConfig.
func NewUpdateConfig(uniqueID, name, stateTopic, latestVersionTopic string, device Device) UpdateConfig {
	return UpdateConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		LatestVersionTopic: latestVersionTopic,
	}
}

// NewVacuumConfig creates a new VacuumConfig.
func NewVacuumConfig(uniqueID, name, commandTopic string, device Device) VacuumConfig {
	return VacuumConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		CommandTopic: commandTopic,
	}
}

// NewValveConfig creates a new ValveConfig.
func NewValveConfig(uniqueID, name, commandTopic, stateTopic string, device Device) ValveConfig {
	return ValveConfig{
		EntityConfig: EntityConfig{
			UniqueID:   uniqueID,
			Name:       name,
			StateTopic: stateTopic,
			Device:     device,
		},
		CommandTopic: commandTopic,
	}
}

// NewWaterHeaterConfig creates a new WaterHeaterConfig.
func NewWaterHeaterConfig(uniqueID, name, tempCmdTopic, currentTempTopic string, device Device) WaterHeaterConfig {
	return WaterHeaterConfig{
		EntityConfig: EntityConfig{
			UniqueID: uniqueID,
			Name:     name,
			Device:   device,
		},
		TemperatureCommandTopic: tempCmdTopic,
		CurrentTemperatureTopic: currentTempTopic,
	}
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
