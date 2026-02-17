package transport

import (
	"runtime"
	"testing"
)

func TestIsUSBSerial(t *testing.T) {
	tests := []struct {
		name string
		port string
		want bool
	}{
		// macOS patterns
		{"macos usb serial", "/dev/cu.usbserial-1420", runtime.GOOS == "darwin"},
		{"macos usb modem", "/dev/cu.usbmodem14201", runtime.GOOS == "darwin"},
		{"macos wch usb serial", "/dev/cu.wchusbserial1420", runtime.GOOS == "darwin"},
		{"macos bluetooth", "/dev/cu.Bluetooth-Incoming-Port", false},
		{"macos tty (not cu)", "/dev/tty.usbserial-1420", false},

		// Linux patterns
		{"linux ttyUSB", "/dev/ttyUSB0", runtime.GOOS == "linux"},
		{"linux ttyACM", "/dev/ttyACM0", runtime.GOOS == "linux"},
		{"linux ttyS (not USB)", "/dev/ttyS0", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isUSBSerial(tt.port); got != tt.want {
				t.Errorf("isUSBSerial(%q) = %v, want %v (GOOS=%s)", tt.port, got, tt.want, runtime.GOOS)
			}
		})
	}
}

func TestDiscover(t *testing.T) {
	// Discover should not error even if no devices are connected.
	devices, err := Discover()
	if err != nil {
		t.Fatalf("Discover: %v", err)
	}

	// We can't assert specific devices in CI, but the slice should be non-nil
	// (go.bug.st/serial returns an empty slice, not nil, when no ports exist).
	t.Logf("Found %d serial device(s)", len(devices))
	for _, d := range devices {
		t.Logf("  %s (USB=%v)", d.Port, d.IsUSB)
	}
}
