// Package tinyhome provides a TinyGo-compatible library for Home Assistant MQTT Discovery.
//
// It uses the jsoniter tinygo-compatible library to handle JSON serialization
// without relying on runtime reflection, making it suitable for resource-constrained
// microcontrollers supported by TinyGo (e.g., ESP32, RP2040, nRF52).
//
// The package implements common Home Assistant MQTT components like Sensors,
// Binary Sensors, Switches, Buttons, Lights, Climate, and Cameras, following the
// Home Assistant MQTT Discovery protocol.
//
// Usage
//
//	package main
//
//	import (
//		"fmt"
//		"github.com/charles-d-burton/tinyhome"
//	)
//
//	func main() {
//		// 1. Define your Device
//		device := tinyhome.NewDevice("my_esp32_device", "Living Room Node")
//		device.Model = "ESP32-C3"
//		device.Manufacturer = "My Maker"
//
//		// 2. Setup Topic Builder
//		topics := tinyhome.NewTopicBuilder("homeassistant", "living_room")
//
//		// 3. Configure an Entity (e.g., Temperature Sensor)
//		sensor := tinyhome.NewSensorConfig(
//			"temp_sensor_1",
//			"Temperature",
//			topics.StateTopic("temp"),
//			device,
//		)
//		sensor.DeviceClass = tinyhome.DeviceClassTemperature
//		sensor.StateClass = tinyhome.StateClassMeasurement
//		sensor.UnitOfMeasurement = tinyhome.UnitCelsius
//		sensor.ExpireAfter = 300 // Mark unavailable if no update in 5 mins
//
//		// 4. Generate Discovery Payload
//		payload, _ := tinyhome.MarshalConfig(sensor)
//		discoveryTopic := tinyhome.DiscoveryTopic("homeassistant", tinyhome.ComponentSensor, "temp_sensor_1")
//
//		fmt.Printf("Publish to: %s\nPayload: %s\n", discoveryTopic, payload)
//	}
package tinyhome