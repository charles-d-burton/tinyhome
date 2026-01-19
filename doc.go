// Package tinyhome provides a TinyGo-compatible library for Home Assistant MQTT Discovery.
//
// It uses the jsoniter tinygo-compatible library to handle JSON serialization
// without relying on runtime reflection, making it suitable for resource-constrained
// microcontrollers supported by TinyGo.
//
// The package implements common Home Assistant MQTT components like Sensors,
// Binary Sensors, Switches, Buttons, Numbers, and Cameras, following the
// Home Assistant MQTT Discovery protocol.
package tinyhome
