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

// LengthUnit represents length/distance units.
//go:generate go run github.com/json-iterator/tinygo/gen
type LengthUnit string

// Temperature Units
const (
	UnitCelsius    = "°C"
	UnitFahrenheit = "°F"
	UnitKelvin     = "K"
)

// Length Units
const (
	UnitMeter      = "m"
	UnitKilometer  = "km"
	UnitCentimeter = "cm"
	UnitMillimeter = "mm"
	UnitInch       = "in"
	UnitFoot       = "ft"
	UnitYard       = "yd"
	UnitMile       = "mi"
)

// Percentage Units
const (
	UnitPercentage = "%"
)

// Pressure Units
const (
	UnitPa    = "Pa"
	UnitHPa   = "hPa"
	UnitKPa   = "kPa"
	UnitBar   = "bar"
	UnitCbar  = "cbar"
	UnitMbar  = "mbar"
	UnitMmHg  = "mmHg"
	UnitInHg  = "inHg"
	UnitPsi   = "psi"
)

// Speed Units
const (
	UnitMetersPerSecond    = "m/s"
	UnitKilometersPerHour  = "km/h"
	UnitMilesPerHour       = "mph"
	UnitInchesPerDay       = "in/d"
	UnitInchesPerHour      = "in/h"
	UnitMillimetersPerDay  = "mm/d"
	UnitMillimetersPerHour = "mm/h"
	UnitKnots              = "kn"
)

// Volume Units
const (
	UnitLiter      = "L"
	UnitMilliliter = "mL"
	UnitGallon     = "gal"
	UnitFluidOunce = "fl. oz."
	UnitCubicMeter = "m³"
	UnitCubicFeet  = "ft³"
)

// Mass Units
const (
	UnitGram      = "g"
	UnitKilogram  = "kg"
	UnitMilligram = "mg"
	UnitMicrogram = "µg"
	UnitOunce     = "oz"
	UnitPound     = "lb"
	UnitStone     = "st"
)

// Power Units
const (
	UnitWatt     = "W"
	UnitKilowatt = "kW"
)

// Energy Units
const (
	UnitWattHour     = "Wh"
	UnitKilowattHour = "kWh"
	UnitMegaJoule    = "MJ"
	UnitGigaJoule    = "GJ"
)

// Electric Units
const (
	UnitAmpere       = "A"
	UnitMilliampere  = "mA"
	UnitVolt         = "V"
	UnitMillivolt    = "mV"
)

// Frequency Units
const (
	UnitHertz     = "Hz"
	UnitKilohertz = "kHz"
	UnitMegahertz = "MHz"
	UnitGigahertz = "GHz"
)

// Light Units
const (
	UnitLux = "lx"
)

// Time Units
const (
	UnitSeconds = "s"
	UnitMinutes = "min"
	UnitHours   = "h"
	UnitDays    = "d"
)

// Data Units
const (
	UnitBit      = "bit"
	UnitByte     = "B"
	UnitKilobyte = "kB"
	UnitMegabyte = "MB"
	UnitGigabyte = "GB"
	UnitTerabyte = "TB"
	UnitPetabyte = "PB"
	UnitExabyte  = "EB"
	UnitZettabyte = "ZB"
	UnitYottabyte = "YB"
	UnitKibibyte = "KiB"
	UnitMebibyte = "MiB"
	UnitGibibyte = "GiB"
	UnitTebibyte = "TiB"
	UnitPebibyte = "PiB"
	UnitExbibyte = "EiB"
	UnitZebibyte = "ZiB"
	UnitYobibyte = "YiB"
)

// Concentration Units
const (
	UnitMicrogramsPerCubicMeter = "µg/m³"
	UnitMilligramsPerCubicMeter = "mg/m³"
	UnitPartsPerMillion         = "ppm"
	UnitPartsPerBillion         = "ppb"
)

// Signal Strength
const (
	UnitDecibel           = "dB"
	UnitDecibelMilliwatts = "dBm"
)