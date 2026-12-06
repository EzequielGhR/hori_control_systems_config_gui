package sysfs

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func mockDevice(t *testing.T) *Device {
	return &Device{Path: t.TempDir(), ID: "test-dev"}
}

func TestFindDeviceIn(t *testing.T) {
	t.Run(
		"returns ErrDeviceNotFound when directory is empty",
		func(t *testing.T) {
			root := t.TempDir()
			_, err := FindDeviceIn(root)
			if !errors.Is(err, ErrDeviceNotFound) {
				t.Fatalf("expected ErrDeviceNotFound, got %v", err)
			}
		},
	)

	t.Run(
		"ignores non-matching devices and regular files",
		func(t *testing.T) {
			root := t.TempDir()

			// Different USB BVID:PID
			if err := os.Mkdir(filepath.Join(root, "0003:046D:C24F.0001"), 0755); err != nil {
				t.Fatal(err)
			}

			// Matching name, but a file instead of a directory
			if err := os.WriteFile(filepath.Join(root, "0003:0F0D:017A.0002"), []byte(""), 0644); err != nil {
				t.Fatal(err)
			}

			_, err := FindDeviceIn(root)
			if !errors.Is(err, ErrDeviceNotFound) {
				t.Fatalf("expected ErrDeviceNotFound, got %v", err)
			}
		},
	)

	t.Run(
		"finds valid HORI device directory",
		func(t *testing.T) {
			root := t.TempDir()
			devName := "0003:0F0D:017A.0005"
			expectedPath := filepath.Join(root, devName)

			if err := os.Mkdir(expectedPath, 0755); err != nil {
				t.Fatal(err)
			}

			dev, err := FindDeviceIn(root)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if dev.ID != devName {
				t.Errorf("expected ID %q, got %q", devName, dev.ID)
			}

			if dev.Path != expectedPath {
				t.Errorf("expected Path %q, got %q", expectedPath, dev.Path)
			}
		},
	)
}

func TestDeviceReadAndWrite(t *testing.T) {
	devDir := t.TempDir()
	pDev := &Device{Path: devDir, ID: "0003:0F0D:017A.0001"}

	// Seed mock sysfs files
	seedFiles := map[string]string{
		NameRange:     "900\n",
		NameWheelDz:   "-2\n",
		NameSwap:      "off\n",
		"corrupt_int": "\tnot-a-number\n",
	}

	for name, content := range seedFiles {
		if err := os.WriteFile(filepath.Join(devDir, name), []byte(content), 0666); err != nil {
			t.Fatal(err)
		}
	}

	t.Run(
		"ReadString trims trailling newline",
		func(t *testing.T) {
			got, err := pDev.ReadString(NameSwap)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != "off" {
				t.Errorf("expected %q, got %q", "off", got)
			}
		},
	)

	t.Run(
		"ReadInt parses positive and negative integers",
		func(t *testing.T) {
			rng, err := pDev.ReadInt(NameRange)
			if err != nil || rng != 900 {
				t.Fatalf("expected 900, got %d (err: %v)", rng, err)
			}

			dz, err := pDev.ReadInt("wheel_deadzone")
			if err != nil || dz != -2 {
				t.Fatalf("expected -2, got %d (err: %v)", dz, err)
			}
		},
	)

	t.Run(
		"ReadInt fails on non-numeric attribute",
		func(t *testing.T) {
			if _, err := pDev.ReadInt("corrupt_int"); err == nil {
				t.Fatal("expected an error parsing non-numeric value, got nil")
			}
		},
	)

	t.Run(
		"WriteValue persists value with trailing newline",
		func(t *testing.T) {
			if err := pDev.WriteValue(NameSwap, "on"); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			raw, err := os.ReadFile(filepath.Join(pDev.Path, NameSwap))
			if err != nil {
				t.Fatal(err)
			}

			if string(raw) != "on\n" {
				t.Errorf("Expected raw file content %q, got %q", "on\n", string(raw))
			}

			got, err := pDev.ReadString(NameSwap)
			if err != nil || got != "on" {
				t.Errorf("expected ReadString %q, got %q (err: %v)", "on", got, err)
			}
		},
	)
}

func TestSetSwap(t *testing.T) {
	type testEntry struct {
		mode    SwapMode
		wantErr bool
	}

	tests := []testEntry{
		{SwapAuto, false},
		{SwapOn, false},
		{SwapOff, false},
		{SwapMode("invalid"), true},
		{SwapMode(""), true},
	}

	for _, tEntry := range tests {
		t.Run(string(tEntry.mode), func(t *testing.T) {
			pDev := mockDevice(t)
			err := pDev.SetSwap(tEntry.mode)
			if (err != nil) != tEntry.wantErr {
				t.Fatalf("SetSwap(%q) error = %v, wantErr = %v", tEntry.mode, err, tEntry.wantErr)
			}
		})
	}

}

func TestSetRange(t *testing.T) {
	type testEntry struct {
		name    string
		deg     int
		wantErr bool
	}

	tests := []testEntry{
		{"game setting zero", 0, false},
		{"minimum valid 180", 180, false},
		{"standard 900", 900, false},
		{"maximum valid 1800", 1800, false},
		{"below minimum 90", 90, true},
		{"above maximum 1890", 1890, true},
		{"non-90 step 500", 500, true},
		{"negative value", -90, true},
	}

	for _, tEntry := range tests {
		t.Run(tEntry.name, func(t *testing.T) {
			pDev := mockDevice(t)
			err := pDev.SetRange(tEntry.deg)

			if (err != nil) != tEntry.wantErr {
				t.Fatalf("SetRange(%d) error = %v, wantErr = %v", tEntry.deg, err, tEntry.wantErr)
			}

			if !tEntry.wantErr {
				got, err := pDev.ReadInt(NameRange)
				if err != nil || got != tEntry.deg {
					t.Errorf("read back range = %d (err: %v), want %d", got, err, tEntry.deg)
				}
			}
		})
	}
}

func TestSetWheelDeadzone(t *testing.T) {
	type testEntry struct {
		name    string
		val     int
		wantErr bool
	}

	tests := []testEntry{
		{"maximum 3", 3, false},
		{"minimum -3", -3, false},
		{"setting 1", 1, false},
		{"setting 0", 0, false},
		{"below minimum -5", -5, true},
		{"above maximum 4", 4, true},
	}

	for _, tEntry := range tests {
		t.Run(tEntry.name, func(t *testing.T) {
			pDev := mockDevice(t)
			err := pDev.SetWheelDeadzone(tEntry.val)

			if (err != nil) != tEntry.wantErr {
				t.Fatalf("SetWheelDeadzone(%d) error = %v, wantErr = %v", tEntry.val, err, tEntry.wantErr)
			}

			if !tEntry.wantErr {
				got, err := pDev.ReadInt(NameWheelDz)
				if err != nil || got != tEntry.val {
					t.Errorf("read back deadzone = %d (err: %v), want %d", got, err, tEntry.val)
				}
			}
		})
	}
}

func TestPedalSensitivity(t *testing.T) {
	type testEntry struct {
		name    string
		pedal   Pedal
		val     int
		wantErr bool
	}

	tests := []testEntry{
		{"Throttle valid 2", PedalThrottle, 2, false},
		{"Clutch minimum", PedalClutch, -3, false},
		{"Brake maximum", PedalBrake, 3, false},
		{"Clutch below minimum", PedalClutch, -4, true},
		{"Brake above maximum", PedalThrottle, 5, true},
		{"Invalid pedal in range", Pedal("clork_sensitivity"), 0, true},
		{"Invalid pedal out of range", Pedal("clork_sensitivity"), 8, true},
	}

	for _, tEntry := range tests {
		t.Run(tEntry.name, func(t *testing.T) {
			pDev := mockDevice(t)
			err := pDev.SetPedalSensitivity(tEntry.pedal, tEntry.val)

			if (err != nil) != tEntry.wantErr {
				t.Fatalf("SetPedalSensitivity(%d) error = %v, wantErr = %v", tEntry.val, err, tEntry.wantErr)
			}

			if !tEntry.wantErr {
				got, err := pDev.ReadInt(string(tEntry.pedal))
				if err != nil || got != tEntry.val {
					t.Errorf("read back %s = %d (err: %v), want %d", string(tEntry.pedal), got, err, tEntry.val)
				}
			}
		})
	}
}

func TestWheelSensitivity(t *testing.T) {
	type testEntry struct {
		name    string
		val     int
		wantErr bool
	}

	tests := []testEntry{
		{"Valid value 0", 0, false},
		{"Max value", 3, false},
		{"Min value", -3, false},
		{"Below minimum", -7, true},
		{"Above maximum", 9, true},
	}

	for _, tEntry := range tests {
		t.Run(tEntry.name, func(t *testing.T) {
			pDev := mockDevice(t)
			err := pDev.SetWheelSensitivity(tEntry.val)

			if (err != nil) != tEntry.wantErr {
				t.Fatalf("SetWheelSensitivity(%d) error = %v, wantErr = %v", tEntry.val, err, tEntry.wantErr)
			}

			if !tEntry.wantErr {
				got, err := pDev.ReadInt(NameWheelSens)
				if err != nil || got != tEntry.val {
					t.Errorf("read back wheel_sensitivity = %d (err: %v), want %d", got, err, tEntry.val)
				}
			}
		})
	}
}

func TestForceFeedbackStrength(t *testing.T) {
	type testEntry struct {
		name    string
		val     int
		wantErr bool
	}

	tests := []testEntry{
		{"Valid strength 6", 6, false},
		{"Over the maximum", 12, true},
		{"Under the minimum", 0, true},
	}

	for _, tEntry := range tests {
		t.Run(tEntry.name, func(t *testing.T) {
			pDev := mockDevice(t)
			err := pDev.SetFFBStrength(tEntry.val)

			if (err != nil) != tEntry.wantErr {
				t.Fatalf("SetFFBStrength(%d) error = %v, wantErr = %v", tEntry.val, err, tEntry.wantErr)
			}

			if !tEntry.wantErr {
				got, err := pDev.ReadInt(NameFFStrength)
				if err != nil || got != tEntry.val {
					t.Errorf("read back ffb_strength = %d (err: %v), want %d", got, err, tEntry.val)
				}
			}
		})
	}
}

func TestForceFeedbackVibration(t *testing.T) {
	type testEntry struct {
		name    string
		val     int
		wantErr bool
	}

	tests := []testEntry{
		{"Valid vibration -1", -1, false},
		{"Over the maximum", 3, true},
		{"Under the minimum", -4, true},
	}

	for _, tEntry := range tests {
		t.Run(tEntry.name, func(t *testing.T) {
			pDev := mockDevice(t)
			err := pDev.SetFFBVibration(tEntry.val)

			if (err != nil) != tEntry.wantErr {
				t.Fatalf("SetFFBVibration(%d) error = %v, wantErr = %v", tEntry.val, err, tEntry.wantErr)
			}

			if !tEntry.wantErr {
				got, err := pDev.ReadInt(NameFFVibration)
				if err != nil || got != tEntry.val {
					t.Errorf("read back ffb_strength = %d (err: %v), want %d", got, err, tEntry.val)
				}
			}
		})
	}
}

func TestStickLevel(t *testing.T) {
	type testEntry struct {
		name    string
		val     int
		wantErr bool
	}

	tests := []testEntry{
		{"Valid stick level 2", 2, false},
		{"Under the minimum", -1, true},
		{"Over the maximum", 5, true},
	}

	for _, tEntry := range tests {
		t.Run(tEntry.name, func(t *testing.T) {
			pDev := mockDevice(t)
			err := pDev.SetStickLevel(tEntry.val)

			if (err != nil) != tEntry.wantErr {
				t.Fatalf("SetStickLevel(%d) error = %v, wantErr = %v", tEntry.val, err, tEntry.wantErr)
			}

			if !tEntry.wantErr {
				got, err := pDev.ReadInt(NameStickLvl)
				if err != nil || got != tEntry.val {
					t.Errorf("read back stick_level = %d (err: %v), want %d", got, err, tEntry.val)
				}
			}
		})
	}
}

func TestGetters(t *testing.T) {
	devDir := t.TempDir()
	pDev := &Device{Path: devDir, ID: "test-dev"}

	// Seed mock sysfs files
	seedFiles := map[string]string{
		NameRange:       "900\n",
		NameWheelDz:     "-2\n",
		NameSwap:        "off\n",
		NameWheelSens:   "3\n",
		NameFFStrength:  "6\n",
		NameFFVibration: "-1\n",
		NameStickLvl:    "2\n",
		NameThrotSens:   "2\n",
		NameBrakeSens:   "3\n",
		NameClutchSens:  "-3\n",
	}

	for name, content := range seedFiles {
		if err := os.WriteFile(filepath.Join(devDir, name), []byte(content), 0666); err != nil {
			t.Fatalf("failed to seed file %s: %v", name, err)
		}
	}

	t.Run("GetSwap", func(t *testing.T) {
		got, err := pDev.GetSwap()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Value != "off" {
			t.Errorf("expected %q, got %q", "off", got.Value)
		}
	})

	t.Run("GetRange", func(t *testing.T) {
		got, err := pDev.GetRange()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Value != 900 {
			t.Errorf("expected 900, got %d", got.Value)
		}
	})

	t.Run("GetWheelDeadzone", func(t *testing.T) {
		got, err := pDev.GetWheelDeadzone()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Value != -2 {
			t.Errorf("expected -2, got %d", got.Value)
		}
	})

	t.Run("GetPedalSensitivity_Throttle", func(t *testing.T) {
		got, err := pDev.GetPedalSensitivity(PedalThrottle)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Value != 2 {
			t.Errorf("expected 2, got %d", got.Value)
		}
	})

	t.Run("GetPedalSensitivity_Brake", func(t *testing.T) {
		got, err := pDev.GetPedalSensitivity(PedalBrake)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Value != 3 {
			t.Errorf("expected 3, got %d", got.Value)
		}
	})

	t.Run("GetPedalSensitivity_Clutch", func(t *testing.T) {
		got, err := pDev.GetPedalSensitivity(PedalClutch)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Value != -3 {
			t.Errorf("expected -3, got %d", got.Value)
		}
	})

	t.Run("GetWheelSensitivity", func(t *testing.T) {
		got, err := pDev.GetWheelSensitivity()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Value != 3 {
			t.Errorf("expected 3, got %d", got.Value)
		}
	})

	t.Run("GetFFBStrength", func(t *testing.T) {
		got, err := pDev.GetFFBStrength()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Value != 6 {
			t.Errorf("expected 6, got %d", got.Value)
		}
	})

	t.Run("GetFFBVibration", func(t *testing.T) {
		got, err := pDev.GetFFBVibration()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Value != -1 {
			t.Errorf("expected -1, got %d", got.Value)
		}
	})

	t.Run("GetStickLevel", func(t *testing.T) {
		got, err := pDev.GetStickLevel()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Value != 2 {
			t.Errorf("expected 2, got %d", got.Value)
		}
	})
}
