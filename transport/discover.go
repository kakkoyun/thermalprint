package transport

import (
	"fmt"
	"runtime"
	"strings"

	"go.bug.st/serial"
)

// DeviceInfo describes a discovered serial device.
type DeviceInfo struct {
	Port string
	// IsUSB indicates whether the port matches USB serial naming conventions.
	IsUSB bool
}

// Discover scans for available serial ports and returns those that look
// like USB serial devices. On macOS, USB serial adapters appear as
// /dev/cu.usbserial-* or /dev/cu.usbmodem-*. On Linux, they appear as
// /dev/ttyUSB* or /dev/ttyACM*.
//
// The filtering is heuristic-based since go.bug.st/serial doesn't expose
// USB VID/PID on all platforms. For most thermal printers connected via
// USB-to-serial chips (CH340, CP210x, PL2303), the naming conventions
// are reliable enough.
func Discover() ([]DeviceInfo, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return nil, fmt.Errorf("transport: enumerate ports: %w", err)
	}

	var devices []DeviceInfo
	for _, port := range ports {
		info := DeviceInfo{Port: port, IsUSB: isUSBSerial(port)}
		devices = append(devices, info)
	}
	return devices, nil
}

// DiscoverUSB returns only USB serial devices, filtering out
// Bluetooth and other serial ports.
func DiscoverUSB() ([]DeviceInfo, error) {
	all, err := Discover()
	if err != nil {
		return nil, err
	}

	var usb []DeviceInfo
	for _, d := range all {
		if d.IsUSB {
			usb = append(usb, d)
		}
	}
	return usb, nil
}

// AutoDetect returns the first USB serial device found, or an error
// if none are available. This is the default device selection strategy
// when the user doesn't specify --device.
func AutoDetect() (string, error) {
	usb, err := DiscoverUSB()
	if err != nil {
		return "", err
	}
	if len(usb) == 0 {
		return "", fmt.Errorf("transport: no USB serial devices found")
	}
	return usb[0].Port, nil
}

// isUSBSerial checks whether a port name matches USB serial conventions.
func isUSBSerial(port string) bool {
	switch runtime.GOOS {
	case "darwin":
		// macOS: /dev/cu.usbserial-*, /dev/cu.usbmodem*, /dev/cu.wchusbserial*
		// The "cu." prefix is for callout devices (outgoing); "tty." is for dial-in.
		// We use cu. because we're initiating communication.
		return strings.Contains(port, "cu.usbserial") ||
			strings.Contains(port, "cu.usbmodem") ||
			strings.Contains(port, "cu.wchusbserial")
	case "linux":
		return strings.Contains(port, "ttyUSB") ||
			strings.Contains(port, "ttyACM")
	default:
		// On Windows, all COM ports are candidates
		return strings.HasPrefix(port, "COM")
	}
}
