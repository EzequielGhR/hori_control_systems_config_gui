package sysfs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// <<< Main constants and type definitions >>>

const DriverDir = "/sys/bus/hid/drivers/hid-hori-control-systems"

var ErrDeviceNotFound = errors.New("HORI Truck Control System not found in sysfs")

type Pedal string
type SwapMode string
type Device struct {
	Path string
	ID   string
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

// <<< Find device >>>

func FindDevice() (*Device, error) {
	return FindDeviceIn(DriverDir)
}

func FindDeviceIn(driverDir string) (*Device, error) {
	matches, err := filepath.Glob(filepath.Join(driverDir, "*0F0D:017A*"))
	if err != nil {
		return nil, err
	}

	for _, m := range matches {
		info, err := os.Stat(m)
		if err == nil && info.IsDir() {
			return &Device{
				Path: m,
				ID:   filepath.Base(m),
			}, nil
		}
	}

	return nil, ErrDeviceNotFound
}

// <<< Helper functions >>>

func (pDevice *Device) ReadString(attr string) (string, error) {
	data, err := os.ReadFile(filepath.Join(pDevice.Path, attr))
	if err != nil {
		return "", err
	}

	return strings.TrimSpace(string(data)), nil
}

func (pDevice *Device) ReadInt(attr string) (int, error) {
	s, err := pDevice.ReadString(attr)
	if err != nil {
		return 0, err
	}

	return strconv.Atoi(s)
}

func (pDevice *Device) WriteValue(attr string, val string) error {
	target := filepath.Join(pDevice.Path, attr)
	if err := os.WriteFile(target, []byte(val+"\n"), 0666); err != nil {
		return fmt.Errorf("write %s=%s: %w", attr, val, err)
	}

	return nil
}

func checkRange(name string, val int, min int, max int) error {
	if val < min || val > max {
		return fmt.Errorf("%s %d out of range [%d..%d]", name, val, min, max)
	}

	return nil
}

// <<< Setters >>>

func (pDevice *Device) SetSwap(mode SwapMode) error {
	switch mode {
	case SwapAuto, SwapOn, SwapOff:
		return pDevice.WriteValue("swap", string(mode))
	default:
		return fmt.Errorf("Invalid swap mode %q: must be auto, on, or off", mode)
	}
}

// SetRange sets steering output range: 0 (game setting) or 180..1800 in 90-degree steps
func (pDevice *Device) SetRange(deg int) error {
	if err := checkRange("steering range", deg, 180, 1800); err != nil && deg != 0 {
		return err
	}

	if deg%90 != 0 {
		return fmt.Errorf("Invalid steering range %d: must be a multiple of 90 degrees", deg)
	}

	return pDevice.WriteValue("range", strconv.Itoa(deg))
}

func (pDevice *Device) SetWheelDeadzone(val int) error {
	if err := checkRange("wheel_deadzone", val, -3, 3); err != nil {
		return err
	}

	return pDevice.WriteValue("wheel_deadzone", strconv.Itoa(val))
}

func (pDevice *Device) SetPedalSensitivity(pedal Pedal, val int) error {
	switch pedal {
	case PedalThrottle, PedalBrake, PedalClutch:
	default:
		return fmt.Errorf("Unknown pedal attribute %q", pedal)
	}

	if err := checkRange(string(pedal), val, -3, 3); err != nil {
		return err
	}

	return pDevice.WriteValue(string(pedal), strconv.Itoa(val))
}

func (pDevice *Device) SetWheelSensitivity(val int) error {
	if err := checkRange("wheel_sensitivity", val, -3, 3); err != nil {
		return err
	}

	return pDevice.WriteValue("wheel_sensitivity", strconv.Itoa(val))
}

func (pDevice *Device) SetFFBStrength(val int) error {
	if err := checkRange("ffb_strength", val, 1, 10); err != nil {
		return err
	}

	return pDevice.WriteValue("ffb_strength", strconv.Itoa(val))
}

func (pDevice *Device) SetFFBVibration(val int) error {
	if err := checkRange("ffb_vibration", val, -2, 2); err != nil {
		return err
	}

	return pDevice.WriteValue("ffb_vibration", strconv.Itoa(val))
}

func (pDevice *Device) SetStickLevel(val int) error {
	if err := checkRange("stick_level", val, 0, 3); err != nil {
		return err
	}

	return pDevice.WriteValue("stick_level", strconv.Itoa(val))
}
