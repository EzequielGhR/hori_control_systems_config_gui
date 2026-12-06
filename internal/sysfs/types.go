package sysfs

import "errors"

const (
	DriverDir       = "/sys/bus/hid/drivers/hid-hori-control-systems"
	NameRange       = "range"
	NameWheelDz     = "wheel_deadzone"
	NameWheelSens   = "wheel_sensitivity"
	NameThrotSens   = "throttle_sensitivity"
	NameBrakeSens   = "brake_sensitivity"
	NameClutchSens  = "clutch_sensitivity"
	NameFFStrength  = "ffb_strength"
	NameFFVibration = "ffb_vibration"
	NameStickLvl    = "stick_level"
	NameSwap        = "swap"
)

type Pedal string

type SwapMode string

type Device struct {
	Path string
	ID   string
}

type IntAttrData struct {
	attribute string
	maxVal    int
	minVal    int
	step      int
}

type IntAttribute struct {
	attribute string
	value     int
	data      *IntAttrData
}

type StrAttribute struct {
	attribute string
	value     string
	options   []string
}

const (
	PedalThrottle Pedal = "throttle_sensitivity"
	PedalBrake    Pedal = "brake_sensitivity"
	PedalClutch   Pedal = "clutch_sensitivity"
)

const (
	SwapAuto SwapMode = "auto"
	SwapOn   SwapMode = "on"
	SwapOff  SwapMode = "off"
)

var (
	ErrDeviceNotFound = errors.New("HORI Truck Control System not found in sysfs")
	RangeAttr         = IntAttrData{NameRange, 1800, 180, 90}
	WheelDZAttr       = IntAttrData{NameWheelDz, 3, -3, 1}
	WheelSensAttr     = IntAttrData{NameWheelSens, 3, -3, 1}
	ThrottleSensAttr  = IntAttrData{NameThrotSens, 3, -3, 1}
	BrakeSensAttr     = IntAttrData{NameBrakeSens, 3, -3, 1}
	ClutchSensAttr    = IntAttrData{NameClutchSens, 3, -3, 1}
	FFBStrengthAttr   = IntAttrData{NameFFStrength, 10, 1, 1}
	FFBVibrationAttr  = IntAttrData{NameFFVibration, 2, -2, 1}
	StickLvlAttr      = IntAttrData{NameStickLvl, 3, 0, 1}
)
