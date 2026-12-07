package sysfs

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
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

func checkRange(val int, pAttr *IntAttrData) error {
	if val < pAttr.MinVal || val > pAttr.MaxVal {
		return fmt.Errorf("%s %d out of range [%d..%d]", pAttr.attribute, val, pAttr.MinVal, pAttr.MaxVal)
	}

	return nil
}

// <<< Setters >>>

func (pDevice *Device) SetSwap(mode SwapMode) error {
	switch mode {
	case SwapAuto, SwapOn, SwapOff:
		return pDevice.WriteValue(NameSwap, string(mode))
	default:
		return fmt.Errorf("Invalid swap mode %q: must be auto, on, or off", mode)
	}
}

// SetRange sets steering output range: 0 (game setting) or 180..1800 in 90-degree steps
func (pDevice *Device) SetRange(deg int) error {
	if err := checkRange(deg, &RangeAttr); err != nil && deg != 0 {
		return err
	}

	if deg%90 != 0 {
		return fmt.Errorf("Invalid steering range %d: must be a multiple of 90 degrees", deg)
	}

	return pDevice.WriteValue(RangeAttr.attribute, strconv.Itoa(deg))
}

func (pDevice *Device) SetWheelDeadzone(val int) error {
	if err := checkRange(val, &WheelDZAttr); err != nil {
		return err
	}

	return pDevice.WriteValue(WheelDZAttr.attribute, strconv.Itoa(val))
}

func (pDevice *Device) SetPedalSensitivity(pedal Pedal, val int) error {
	pAttr := &IntAttrData{}

	switch pedal {
	case PedalThrottle:
		pAttr = &ThrottleSensAttr
	case PedalBrake:
		pAttr = &BrakeSensAttr
	case PedalClutch:
		pAttr = &ClutchSensAttr
	default:
		return fmt.Errorf("Unknown pedal attribute %q", pedal)
	}

	if err := checkRange(val, pAttr); err != nil {
		return err
	}

	return pDevice.WriteValue(string(pedal), strconv.Itoa(val))
}

func (pDevice *Device) SetWheelSensitivity(val int) error {
	if err := checkRange(val, &WheelSensAttr); err != nil {
		return err
	}

	return pDevice.WriteValue(WheelSensAttr.attribute, strconv.Itoa(val))
}

func (pDevice *Device) SetFFBStrength(val int) error {
	if err := checkRange(val, &FFBStrengthAttr); err != nil {
		return err
	}

	return pDevice.WriteValue(FFBStrengthAttr.attribute, strconv.Itoa(val))
}

func (pDevice *Device) SetFFBVibration(val int) error {
	if err := checkRange(val, &FFBVibrationAttr); err != nil {
		return err
	}

	return pDevice.WriteValue(FFBVibrationAttr.attribute, strconv.Itoa(val))
}

func (pDevice *Device) SetStickLevel(val int) error {
	if err := checkRange(val, &StickLvlAttr); err != nil {
		return err
	}

	return pDevice.WriteValue(StickLvlAttr.attribute, strconv.Itoa(val))
}

// <<< Getters >>>

func (pDevice *Device) GetSwap() (*StrAttribute, error) {
	swap, err := pDevice.ReadString(NameSwap)
	if err != nil {
		return &StrAttribute{}, err
	}

	return &StrAttribute{Attribute: NameSwap, Value: strings.Split(swap, " ")[0], Options: []string{string(SwapAuto), string(SwapOff), string(SwapOn)}}, nil
}

func (pDevice *Device) GetRange() (*IntAttribute, error) {
	rangeVal, err := pDevice.ReadInt(NameRange)
	if err != nil {
		return &IntAttribute{}, err
	}

	return &IntAttribute{Attribute: NameRange, Value: rangeVal, Data: &RangeAttr}, nil
}

func (pDevice *Device) GetWheelDeadzone() (*IntAttribute, error) {
	dz, err := pDevice.ReadInt(NameWheelDz)
	if err != nil {
		return &IntAttribute{}, err
	}

	return &IntAttribute{Attribute: NameWheelDz, Value: dz, Data: &WheelDZAttr}, nil
}

func (pDevice *Device) GetPedalSensitivity(pedal Pedal) (*IntAttribute, error) {
	switch pedal {
	case PedalThrottle:
		sens, err := pDevice.ReadInt(NameThrotSens)
		if err != nil {
			return &IntAttribute{}, err
		}

		return &IntAttribute{Attribute: NameThrotSens, Value: sens, Data: &ThrottleSensAttr}, nil
	case PedalBrake:
		sens, err := pDevice.ReadInt(NameBrakeSens)
		if err != nil {
			return &IntAttribute{}, err
		}

		return &IntAttribute{Attribute: NameBrakeSens, Value: sens, Data: &BrakeSensAttr}, nil
	case PedalClutch:
		sens, err := pDevice.ReadInt(NameClutchSens)
		if err != nil {
			return &IntAttribute{}, err
		}

		return &IntAttribute{Attribute: NameClutchSens, Value: sens, Data: &ClutchSensAttr}, nil
	default:
		return &IntAttribute{}, fmt.Errorf("Unknown pedal attribute %q", pedal)
	}
}

func (pDevice *Device) GetWheelSensitivity() (*IntAttribute, error) {
	sens, err := pDevice.ReadInt(NameWheelSens)
	if err != nil {
		return &IntAttribute{}, err
	}

	return &IntAttribute{Attribute: NameWheelSens, Value: sens, Data: &WheelSensAttr}, nil
}

func (pDevice *Device) GetFFBStrength() (*IntAttribute, error) {
	strength, err := pDevice.ReadInt(NameFFStrength)
	if err != nil {
		return &IntAttribute{}, err
	}

	return &IntAttribute{Attribute: NameFFStrength, Value: strength, Data: &FFBStrengthAttr}, nil
}

func (pDevice *Device) GetFFBVibration() (*IntAttribute, error) {
	vibration, err := pDevice.ReadInt(NameFFVibration)
	if err != nil {
		return &IntAttribute{}, err
	}

	return &IntAttribute{Attribute: NameFFVibration, Value: vibration, Data: &FFBVibrationAttr}, nil
}

func (pDevice *Device) GetStickLevel() (*IntAttribute, error) {
	stickLvl, err := pDevice.ReadInt(NameStickLvl)
	if err != nil {
		return &IntAttribute{}, err
	}

	return &IntAttribute{Attribute: NameStickLvl, Value: stickLvl, Data: &StickLvlAttr}, nil
}
