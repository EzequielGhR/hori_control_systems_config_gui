package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/EzequielGhR/hori_control_systems_config_gui/internal/sysfs"
)

type Payload struct {
	swap                *sysfs.StrAttribute
	wheelRange          *sysfs.IntAttribute
	wheelSensitivity    *sysfs.IntAttribute
	wheelDeadzone       *sysfs.IntAttribute
	throttleSensitivity *sysfs.IntAttribute
	brakeSensitivity    *sysfs.IntAttribute
	clutchSensitivity   *sysfs.IntAttribute
	ffbStrength         *sysfs.IntAttribute
	ffbVibration        *sysfs.IntAttribute
	stickLevel          *sysfs.IntAttribute
}

type ConfigValues struct {
	swap                sysfs.SwapMode
	wheelRange          int
	wheelSensitivity    int
	wheelDeadzone       int
	throttleSensitivity int
	brakeSensitivity    int
	clutchSensitivity   int
	ffbStrength         int
	ffbVibration        int
	stickLevel          int
}

type FormState struct {
	initial ConfigValues
	draft   ConfigValues
}

func (f *FormState) isDirty() bool {
	return f.draft != f.initial
}

var formState = FormState{}

func setConfig(payload *Payload) ConfigValues {
	return ConfigValues{
		swap:                sysfs.SwapMode(payload.swap.Value),
		wheelRange:          payload.wheelRange.Value,
		wheelSensitivity:    payload.wheelSensitivity.Value,
		wheelDeadzone:       payload.wheelDeadzone.Value,
		throttleSensitivity: payload.throttleSensitivity.Value,
		brakeSensitivity:    payload.brakeSensitivity.Value,
		clutchSensitivity:   payload.clutchSensitivity.Value,
		ffbStrength:         payload.ffbStrength.Value,
		ffbVibration:        payload.ffbVibration.Value,
		stickLevel:          payload.stickLevel.Value,
	}
}

func setFormState(payload *Payload) FormState {
	conf := setConfig(payload)
	return FormState{
		initial: conf,
		draft:   conf,
	}
}

func fetchData(pDevice *sysfs.Device) (*Payload, error) {
	payload := &Payload{}
	err := error(nil)

	payload.swap, err = pDevice.GetSwap()
	if err != nil {
		return payload, err
	}

	payload.wheelRange, err = pDevice.GetRange()
	if err != nil {
		return payload, err
	}

	payload.wheelSensitivity, err = pDevice.GetWheelSensitivity()
	if err != nil {
		return payload, err
	}

	payload.wheelDeadzone, err = pDevice.GetWheelDeadzone()
	if err != nil {
		return payload, err
	}

	payload.throttleSensitivity, err = pDevice.GetPedalSensitivity(sysfs.PedalThrottle)
	if err != nil {
		return payload, err
	}

	payload.brakeSensitivity, err = pDevice.GetPedalSensitivity(sysfs.PedalBrake)
	if err != nil {
		return payload, err
	}

	payload.clutchSensitivity, err = pDevice.GetPedalSensitivity(sysfs.PedalClutch)
	if err != nil {
		return payload, err
	}

	payload.ffbStrength, err = pDevice.GetFFBStrength()
	if err != nil {
		return payload, err
	}

	payload.ffbVibration, err = pDevice.GetFFBVibration()
	if err != nil {
		return payload, err
	}

	payload.stickLevel, err = pDevice.GetStickLevel()
	if err != nil {
		return payload, err
	}

	return payload, nil
}

func strAttrBox(attr *sysfs.StrAttribute, onChange func(string)) fyne.CanvasObject {
	selectWidget := widget.NewSelect(attr.Options, onChange)

	selectWidget.SetSelected(attr.Value)
	return selectWidget
}

func intSliderRow(attr *sysfs.IntAttribute, onChange func(int)) fyne.CanvasObject {
	label := widget.NewLabel(fmt.Sprintf("%d", attr.Value))
	label.Alignment = fyne.TextAlignTrailing

	slider := widget.NewSlider(float64(attr.Data.MinVal), float64(attr.Data.MaxVal))
	slider.Step = float64(attr.Data.Step)
	slider.SetValue(float64(attr.Value))

	slider.OnChanged = func(f float64) {
		intVal := int(f)
		label.SetText(fmt.Sprintf("%d", intVal))
	}

	slider.OnChangeEnded = func(f float64) {
		onChange(int(f))
	}

	return container.NewBorder(nil, nil, nil, nil, slider, label)
}

func rangeControlRow(attr *sysfs.IntAttribute, onChange func(int)) fyne.CanvasObject {
	isGameSetting := attr.Value == 0
	initialDeg := attr.Value
	if isGameSetting {
		initialDeg = 900
	}

	label := widget.NewLabel(fmt.Sprintf("%d°", attr.Value))
	if isGameSetting {
		label.SetText("0° (Game)")
	}

	slider := widget.NewSlider(float64(attr.Data.MinVal), float64(attr.Data.MaxVal))
	slider.Step = float64(attr.Data.Step)
	slider.SetValue(float64(initialDeg))

	check := widget.NewCheck("Game Setting (0)", nil)
	check.SetChecked(isGameSetting)
	if isGameSetting {
		slider.Disable()
	}

	slider.OnChanged = func(f float64) {
		label.SetText(fmt.Sprintf("%d°", int(f)))
	}

	slider.OnChangeEnded = func(f float64) {
		onChange(int(f))
	}

	check.OnChanged = func(checked bool) {
		if checked {
			slider.Disable()
			label.SetText("0° (Game)")
			onChange(0)
		} else {
			slider.Enable()
			deg := int(slider.Value)
			label.SetText(fmt.Sprintf("%d°", deg))
			onChange(deg)
		}
	}

	rightBox := container.NewHBox(label, check)
	vBox := container.NewVBox(rightBox, slider)
	return container.NewBorder(nil, nil, nil, nil, vBox)
}

func stylishLabel(text string) fyne.CanvasObject {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func main() {
	cfgApp := app.NewWithID("io.github.hori_control_systems_config_gui")
	window := cfgApp.NewWindow("HORI Truck Control System")
	window.Resize(fyne.NewSize(800, 600))

	device, err := sysfs.FindDevice()
	if err != nil {
		window.SetContent(
			container.NewCenter(
				widget.NewLabel("Wheel not detected.\nConnect the HORI Truck Control System and ensure hid-hori is loaded"),
			),
		)

		window.ShowAndRun()
		return
	}

	payload, err := fetchData(device)
	if err != nil {
		window.SetContent(
			container.NewCenter(
				widget.NewLabel("Failed to fetch data from sysfs. Make sure the driver is working"),
			),
		)
		return
	}

	formState = setFormState(payload)

	header := widget.NewLabelWithStyle(
		fmt.Sprintf("Connected: %s", device.ID),
		fyne.TextAlignLeading,
		fyne.TextStyle{Bold: true, Italic: true},
	)

	applyBtn := widget.NewButton("Apply", nil)
	applyBtn.Importance = widget.HighImportance
	applyBtn.Disable()

	revertBtn := widget.NewButton("Revert", nil)
	revertBtn.Disable()

	updateButtons := func() {
		if formState.isDirty() {
			applyBtn.Enable()
			revertBtn.Enable()
		} else {
			applyBtn.Disable()
			revertBtn.Disable()
		}
	}

	mainContent := container.NewVBox(
		stylishLabel(payload.swap.Attribute),
		strAttrBox(payload.swap, func(s string) {
			payload.swap.Value = s
			formState.draft.swap = sysfs.SwapMode(s)
			updateButtons()
		}),
		widget.NewSeparator(),

		stylishLabel(payload.wheelRange.Attribute),
		rangeControlRow(payload.wheelRange, func(i int) {
			payload.wheelRange.Value = i
			formState.draft.wheelRange = i
			updateButtons()
		}),
		widget.NewSeparator(),

		stylishLabel(payload.wheelSensitivity.Attribute),
		intSliderRow(payload.wheelSensitivity, func(i int) {
			payload.wheelSensitivity.Value = i
			formState.draft.wheelSensitivity = i
			updateButtons()
		}),
		widget.NewSeparator(),

		stylishLabel(payload.wheelDeadzone.Attribute),
		intSliderRow(payload.wheelDeadzone, func(i int) {
			payload.wheelDeadzone.Value = i
			formState.draft.wheelDeadzone = i
			updateButtons()
		}),
		widget.NewSeparator(),

		stylishLabel(payload.throttleSensitivity.Attribute),
		intSliderRow(payload.throttleSensitivity, func(i int) {
			payload.throttleSensitivity.Value = i
			formState.draft.throttleSensitivity = i
			updateButtons()
		}),
		widget.NewSeparator(),

		stylishLabel(payload.brakeSensitivity.Attribute),
		intSliderRow(payload.brakeSensitivity, func(i int) {
			payload.brakeSensitivity.Value = i
			formState.draft.brakeSensitivity = i
			updateButtons()
		}),
		widget.NewSeparator(),

		stylishLabel(payload.clutchSensitivity.Attribute),
		intSliderRow(payload.clutchSensitivity, func(i int) {
			payload.clutchSensitivity.Value = i
			formState.draft.clutchSensitivity = i
			updateButtons()
		}),
		widget.NewSeparator(),

		stylishLabel(payload.ffbStrength.Attribute),
		intSliderRow(payload.ffbStrength, func(i int) {
			payload.ffbStrength.Value = i
			formState.draft.ffbStrength = i
			updateButtons()
		}),
		widget.NewSeparator(),

		stylishLabel(payload.ffbVibration.Attribute),
		intSliderRow(payload.ffbVibration, func(i int) {
			payload.ffbVibration.Value = i
			formState.draft.ffbVibration = i
			updateButtons()
		}),
		widget.NewSeparator(),

		stylishLabel(payload.stickLevel.Attribute),
		intSliderRow(payload.stickLevel, func(i int) {
			payload.stickLevel.Value = i
			formState.draft.stickLevel = i
			updateButtons()
		}),
	)

	scrollable := container.NewScroll(mainContent)
	scrollable.SetMinSize(fyne.NewSize(700, 500))

	formButtons := container.NewHBox(revertBtn, applyBtn)

	window.SetContent(
		container.NewVBox(
			header,
			widget.NewSeparator(),
			scrollable,
			widget.NewSeparator(),
			formButtons,
		),
	)

	window.ShowAndRun()
}
