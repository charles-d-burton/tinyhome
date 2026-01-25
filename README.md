# tinyhome

A **TinyGo-compatible** Go library for **Home Assistant MQTT Discovery**.

`tinyhome` provides a structured, type-safe way to generate Home Assistant MQTT discovery payloads without relying on runtime reflection. This makes it ideal for microcontrollers (ESP32, RP2040, etc.) running TinyGo, where binary size and memory usage are critical.

## Features

- 🚀 **TinyGo Ready**: Uses code generation via `json-iterator/tinygo` to avoid `reflect` package overhead.
- 🏠 **Full Support**: Supports **all** standard Home Assistant MQTT components (Sensor, Light, Switch, Camera, Climate, etc.).
- 📦 **Zero-Config**: Comes with pre-generated JSON adapters, so you don't need to run generators unless you extend the library.
- 🛠 **Helper Functions**: Easy-to-use constructors for common entities.

## Installation

```bash
go get github.com/charles-d-burton/tinyhome
```

## Supported Components

| Category | Components |
| :--- | :--- |
| **Sensors** | `sensor`, `binary_sensor`, `number`, `select`, `text`, `update` |
| **Controls** | `switch`, `button`, `light`, `cover`, `fan`, `lock`, `humidifier`, `valve`, `water_heater`, `siren`, `vacuum` |
| **Others** | `camera`, `image`, `climate`, `device_tracker`, `device_automation`, `event`, `lawn_mower`, `notify`, `scene`, `tag` |

## Usage

This library focuses on generating the **configuration payloads** and **topics**. You will need an MQTT client (like `paho.mqtt.golang` or a TinyGo-specific MQTT driver) to actually publish the messages.

### 1. Define your Device

Create a device definition. This groups your entities together in the Home Assistant registry.

```go
import "github.com/charles-d-burton/tinyhome"

// Define the device once
device := tinyhome.NewDevice("my_esp32_device_id", "Living Room Node")
device.Model = "ESP32-C3"
device.Manufacturer = "My Custom Maker"
device.SwVersion = "1.0.0"

// Create a topic builder for this device
// Topics will follow: home/living_room/<entity>/<action>
topics := tinyhome.NewTopicBuilder("home", "living_room")
```

### 2. Create Entity Configurations

Use the helper functions to create configurations for your sensors and controls.

#### Example: Temperature Sensor

```go
// Arguments: UniqueID, Name, StateTopic, Device
tempSensor := tinyhome.NewSensorConfig(
    "living_room_temp",
    "Temperature",
    topics.StateTopic("temp"),
    device,
)
tempSensor.UnitOfMeasurement = tinyhome.UnitCelsius
tempSensor.DeviceClass = tinyhome.DeviceClassTemperature
tempSensor.StateClass = tinyhome.StateClassMeasurement
```

#### Example: Light

```go
// Arguments: UniqueID, Name, CommandTopic, StateTopic, Device
light := tinyhome.NewLightConfig(
    "living_room_light",
    "Main Light",
    topics.CommandTopic("light"),
    topics.StateTopic("light"),
    device,
)
light.BrightnessCommandTopic = topics.Topic("light", "brightness/set")
light.BrightnessScale = 255
```

### 3. Generate Topics and Payloads

Serialize the configurations to JSON and determine the correct topic to publish to.

```go
// 1. Get the Discovery Topic
// Format: <prefix>/<component>/<node_id>/config
topic := tinyhome.DiscoveryTopic(tinyhome.DefaultDiscoveryPrefix, tinyhome.ComponentSensor, "living_room_temp")

// Alternatively, use an empty string for the default prefix ("homeassistant")
// topic := tinyhome.DiscoveryTopic("", tinyhome.ComponentSensor, "living_room_temp")

// 2. Marshal the Payload
// Uses the optimized jsoniter-tinygo adapters
payload, err := tinyhome.MarshalConfig(tempSensor)
if err != nil {
    panic(err)
}

// 3. Publish (Pseudocode using your MQTT client)
// mqttClient.Publish(topic, 0, true, payload)
```

### 4. Updating State

You can use standard JSON marshaling or simple strings to update state, but `tinyhome` provides a helper if you want to reuse the optimized marshaler for your own structs (requires generating adapters) or simple types.

```go
// Publishing state
mqttClient.Publish(topics.StateTopic("temp"), 0, false, []byte("24.5"))
```

## Advanced: Custom Code Generation

This library includes pre-generated `*_json.go` files for all supported Home Assistant types. You generally **do not** need to run `go generate`.

However, if you modify the structs or add new ones and want to maintain TinyGo compatibility:

1. Install the generator:
   ```bash
   go install github.com/json-iterator/tinygo/gen@latest
   ```
2. Run generation:
   ```bash
   go generate ./...
   ```

## License

MIT License - see [LICENSE](LICENSE) for details.