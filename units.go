package tinyhome

// Unit is a generic unit of measurement type.
//go:generate go run github.com/json-iterator/tinygo/gen
type Unit string

// TemperatureUnit represents temperature units.
//go:generate go run github.com/json-iterator/tinygo/gen
type TemperatureUnit string

// PressureUnit represents pressure units.
//go:generate go run github.com/json-iterator/tinygo/gen
type PressureUnit string

// SpeedUnit represents speed units.
//go:generate go run github.com/json-iterator/tinygo/gen
type SpeedUnit string

// VolumeUnit represents volume units.
//go:generate go run github.com/json-iterator/tinygo/gen
type VolumeUnit string

// MassUnit represents mass units.
//go:generate go run github.com/json-iterator/tinygo/gen
type MassUnit string

// PowerUnit represents power units.
//go:generate go run github.com/json-iterator/tinygo/gen
type PowerUnit string

// EnergyUnit represents energy units.
//go:generate go run github.com/json-iterator/tinygo/gen
type EnergyUnit string

// ElectricCurrentUnit represents electric current units.
//go:generate go run github.com/json-iterator/tinygo/gen
type ElectricCurrentUnit string

// ElectricPotentialUnit represents electric potential units.
//go:generate go run github.com/json-iterator/tinygo/gen
type ElectricPotentialUnit string

// FrequencyUnit represents frequency units.
//go:generate go run github.com/json-iterator/tinygo/gen
type FrequencyUnit string

// IlluminanceUnit represents light intensity units.
//go:generate go run github.com/json-iterator/tinygo/gen
type IlluminanceUnit string

// TimeUnit represents time units.
//go:generate go run github.com/json-iterator/tinygo/gen
type TimeUnit string

// DataRateUnit represents data transfer rate units.
//go:generate go run github.com/json-iterator/tinygo/gen
type DataRateUnit string

// DataSizeUnit represents data size units.
//go:generate go run github.com/json-iterator/tinygo/gen
type DataSizeUnit string

// ConcentrationUnit represents density/concentration units.
//go:generate go run github.com/json-iterator/tinygo/gen
type ConcentrationUnit string

// SignalStrengthUnit represents signal strength units.
//go:generate go run github.com/json-iterator/tinygo/gen
type SignalStrengthUnit string

// PercentageUnit represents percentage.
//go:generate go run github.com/json-iterator/tinygo/gen
type PercentageUnit string

// Temperature Units
const (
	UnitCelsius    TemperatureUnit = "°C"
	UnitFahrenheit TemperatureUnit = "°F"
	UnitKelvin     TemperatureUnit = "K"
)

// Percentage Units
const (
	UnitPercentage PercentageUnit = "%"
)

// Pressure Units
const (
	UnitPa    PressureUnit = "Pa"
	UnitHPa   PressureUnit = "hPa"
	UnitKPa   PressureUnit = "kPa"
	UnitBar   PressureUnit = "bar"
	UnitCbar  PressureUnit = "cbar"
	UnitMbar  PressureUnit = "mbar"
	UnitMmHg  PressureUnit = "mmHg"
	UnitInHg  PressureUnit = "inHg"
	UnitPsi   PressureUnit = "psi"
)

// Speed Units
const (
	UnitMetersPerSecond   SpeedUnit = "m/s"
	UnitKilometersPerHour SpeedUnit = "km/h"
	UnitMilesPerHour      SpeedUnit = "mph"
	UnitInchesPerDay      SpeedUnit = "in/d"
	UnitInchesPerHour     SpeedUnit = "in/h"
	UnitMillimetersPerDay SpeedUnit = "mm/d"
	UnitMillimetersPerHour SpeedUnit = "mm/h"
	UnitKnots             SpeedUnit = "kn"
)

// Volume Units
const (
	UnitLiter      VolumeUnit = "L"
	UnitMilliliter VolumeUnit = "mL"
	UnitGallon     VolumeUnit = "gal"
	UnitFluidOunce VolumeUnit = "fl. oz."
	UnitCubicMeter VolumeUnit = "m³"
	UnitCubicFeet  VolumeUnit = "ft³"
)

// Mass Units
const (
	UnitGram      MassUnit = "g"
	UnitKilogram  MassUnit = "kg"
	UnitMilligram MassUnit = "mg"
	UnitMicrogram MassUnit = "µg"
	UnitOunce     MassUnit = "oz"
	UnitPound     MassUnit = "lb"
	UnitStone     MassUnit = "st"
)

// Power Units
const (
	UnitWatt     PowerUnit = "W"
	UnitKilowatt PowerUnit = "kW"
)

// Energy Units
const (
	UnitWattHour     EnergyUnit = "Wh"
	UnitKilowattHour EnergyUnit = "kWh"
	UnitMegaJoule    EnergyUnit = "MJ"
	UnitGigaJoule    EnergyUnit = "GJ"
)

// Electric Units
const (
	UnitAmpere       ElectricCurrentUnit   = "A"
	UnitMilliampere  ElectricCurrentUnit   = "mA"
	UnitVolt         ElectricPotentialUnit = "V"
	UnitMillivolt    ElectricPotentialUnit = "mV"
)

// Frequency Units
const (
	UnitHertz     FrequencyUnit = "Hz"
	UnitKilohertz FrequencyUnit = "kHz"
	UnitMegahertz FrequencyUnit = "MHz"
	UnitGigahertz FrequencyUnit = "GHz"
)

// Light Units
const (
	UnitLux IlluminanceUnit = "lx"
)

// Time Units
const (
	UnitSeconds TimeUnit = "s"
	UnitMinutes TimeUnit = "min"
	UnitHours   TimeUnit = "h"
	UnitDays    TimeUnit = "d"
)

// Data Units
const (
	UnitBit      DataSizeUnit = "bit"
	UnitByte     DataSizeUnit = "B"
	UnitKilobyte DataSizeUnit = "kB"
	UnitMegabyte DataSizeUnit = "MB"
	UnitGigabyte DataSizeUnit = "GB"
	UnitTerabyte DataSizeUnit = "TB"
	UnitPetabyte DataSizeUnit = "PB"
	UnitExabyte  DataSizeUnit = "EB"
	UnitZettabyte DataSizeUnit = "ZB"
	UnitYottabyte DataSizeUnit = "YB"
	UnitKibibyte DataSizeUnit = "KiB"
	UnitMebibyte DataSizeUnit = "MiB"
	UnitGibibyte DataSizeUnit = "GiB"
	UnitTebibyte DataSizeUnit = "TiB"
	UnitPebibyte DataSizeUnit = "PiB"
	UnitExbibyte DataSizeUnit = "EiB"
	UnitZebibyte DataSizeUnit = "ZiB"
	UnitYobibyte DataSizeUnit = "YiB"
)

// Concentration Units
const (
	UnitMicrogramsPerCubicMeter ConcentrationUnit = "µg/m³"
	UnitMilligramsPerCubicMeter ConcentrationUnit = "mg/m³"
	UnitPartsPerMillion         ConcentrationUnit = "ppm"
	UnitPartsPerBillion         ConcentrationUnit = "ppb"
)

// Signal Strength
const (
	UnitDecibel           SignalStrengthUnit = "dB"
	UnitDecibelMilliwatts SignalStrengthUnit = "dBm"
)