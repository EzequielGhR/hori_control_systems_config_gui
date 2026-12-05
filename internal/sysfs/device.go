package sysfs

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const DriverDir = "/sys/bus/hid/drivers/hid-hori-control-systems"

var ErrDeviceNotFound = errors.New("HORI Truck Control System not found in sysfs")

type SwapMode string
type Device struct {
	Path string
	ID   string
}

const (
	SwapAuto SwapMode = "auto"
	SwapOn   SwapMode = "on"
	SwapOff  SwapMode = "off"
)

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

func (pDevice *Device) SetSwap(mode SwapMode) error {
	switch mode {
	case SwapAuto, SwapOn, SwapOff:
		return pDevice.WriteValue("swap", string(mode))
	default:
		return fmt.Errorf("Invalid swap mode %q: must be auto, on, or off", mode)
	}
}
