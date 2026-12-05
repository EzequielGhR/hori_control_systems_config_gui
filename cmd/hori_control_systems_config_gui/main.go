package main

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/EzequielGhR/hori_control_systems_config_gui/internal/sysfs"
)

func main() {
	cfgApp := app.NewWithID("io.github.hori_control_systems_config_gui")
	window := cfgApp.NewWindow("HORI Truck Control System")
	window.Resize(fyne.NewSize(460, 420))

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

	currentRange, _ := device.ReadInt("range")
	currentSwap, _ := device.ReadString("swap")

	header := widget.NewLabelWithStyle(
		fmt.Sprintf("Connected: %s (Range: %d | Swap: %s)", device.ID, currentRange, currentSwap),
		fyne.TextAlignLeading,
		fyne.TextStyle{Bold: true},
	)

	window.SetContent(
		container.NewVBox(
			header,
			widget.NewSeparator(),
			widget.NewLabel("Ready to wire up the 10 hardware controls"),
		),
	)

	window.ShowAndRun()
}
