package transport

import (
	"runtime"
	"testing"
)

func TestClassifyPort(t *testing.T) {
	tests := []struct {
		name string
		port string
		want ConnType
	}{
		// macOS USB patterns
		{"macos usb serial", "/dev/cu.usbserial-1420", ConnUSB},
		{"macos usb modem", "/dev/cu.usbmodem14201", ConnUSB},
		{"macos wch usb serial", "/dev/cu.wchusbserial1420", ConnUSB},

		// macOS Bluetooth patterns
		{"macos bluetooth printer", "/dev/cu.BlueToothPrinter", ConnBluetooth},
		{"macos bt printer", "/dev/cu.BT-Printer-1234", ConnBluetooth},
		{"macos nt printer", "/dev/cu.NT-1809DD", ConnBluetooth},

		// macOS other
		{"macos bluetooth incoming", "/dev/cu.Bluetooth-Incoming-Port", ConnOther},
		{"macos debug console", "/dev/cu.debug-console", ConnOther},
		{"macos tty (not cu)", "/dev/tty.usbserial-1420", ConnOther},
	}

	if runtime.GOOS != "darwin" {
		t.Skip("macOS-specific port classification tests")
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classifyPort(tt.port); got != tt.want {
				t.Errorf("classifyPort(%q) = %v, want %v", tt.port, got, tt.want)
			}
		})
	}
}

func TestClassifyLinux(t *testing.T) {
	tests := []struct {
		name string
		port string
		want ConnType
	}{
		{"linux ttyUSB", "/dev/ttyUSB0", ConnUSB},
		{"linux ttyACM", "/dev/ttyACM0", ConnUSB},
		{"linux rfcomm", "/dev/rfcomm0", ConnBluetooth},
		{"linux ttyS (not USB)", "/dev/ttyS0", ConnOther},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classifyLinux(tt.port); got != tt.want {
				t.Errorf("classifyLinux(%q) = %v, want %v", tt.port, got, tt.want)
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

	t.Logf("Found %d serial device(s)", len(devices))
	for _, d := range devices {
		t.Logf("  %s (%s)", d.Port, d.Conn)
	}
}
