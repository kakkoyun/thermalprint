package transport

import (
	"fmt"
	"runtime"
	"strings"

	"go.bug.st/serial"
)

// ConnType describes how a serial port connects to the host.
type ConnType string

const (
	ConnUSB       ConnType = "USB"
	ConnBluetooth ConnType = "Bluetooth"
	ConnOther     ConnType = "Other"
)

// DeviceInfo describes a discovered serial device.
type DeviceInfo struct {
	Port string
	Conn ConnType
}

// Discover scans for available serial ports and classifies each one
// by connection type. On macOS, USB serial adapters appear as
// /dev/cu.usbserial-* or /dev/cu.usbmodem-*, and Bluetooth serial
// ports appear as /dev/cu.BlueToothPrinter or similar.
func Discover() ([]DeviceInfo, error) {
	ports, err := serial.GetPortsList()
	if err != nil {
		return nil, fmt.Errorf("transport: enumerate ports: %w", err)
	}

	var devices []DeviceInfo
	for _, port := range ports {
		info := DeviceInfo{Port: port, Conn: classifyPort(port)}
		devices = append(devices, info)
	}
	return devices, nil
}

// DiscoverPrinters returns serial ports that are likely thermal printers:
// USB serial devices and Bluetooth printer ports. Filters out debug consoles,
// dial-in (tty.) ports, and other non-printer serial ports.
func DiscoverPrinters() ([]DeviceInfo, error) {
	all, err := Discover()
	if err != nil {
		return nil, err
	}

	var printers []DeviceInfo
	for _, d := range all {
		if d.Conn == ConnUSB || d.Conn == ConnBluetooth {
			printers = append(printers, d)
		}
	}
	return printers, nil
}

// AutoDetect returns the first likely printer device found.
// It prefers USB serial devices over Bluetooth.
func AutoDetect() (string, error) {
	printers, err := DiscoverPrinters()
	if err != nil {
		return "", err
	}
	if len(printers) == 0 {
		return "", fmt.Errorf("transport: no printer devices found (USB or Bluetooth)")
	}

	// Prefer USB over Bluetooth
	for _, p := range printers {
		if p.Conn == ConnUSB {
			return p.Port, nil
		}
	}
	return printers[0].Port, nil
}

// classifyPort determines the connection type from the port name.
func classifyPort(port string) ConnType {
	switch runtime.GOOS {
	case "darwin":
		return classifyDarwin(port)
	case "linux":
		return classifyLinux(port)
	default:
		if strings.HasPrefix(port, "COM") {
			return ConnOther
		}
		return ConnOther
	}
}

// classifyDarwin classifies macOS serial port names.
// On macOS, serial ports come in pairs: cu.* (callout) and tty.* (dial-in).
// We only care about cu.* since we're initiating communication.
func classifyDarwin(port string) ConnType {
	// USB serial adapters (CH340, CP210x, PL2303, WCH)
	if strings.Contains(port, "cu.usbserial") ||
		strings.Contains(port, "cu.usbmodem") ||
		strings.Contains(port, "cu.wchusbserial") {
		return ConnUSB
	}

	// Bluetooth serial ports that look like printers
	if strings.Contains(port, "cu.BlueToothPrinter") ||
		strings.Contains(port, "cu.BT-Printer") ||
		strings.Contains(port, "cu.NT-") {
		return ConnBluetooth
	}

	return ConnOther
}

// classifyLinux classifies Linux serial port names.
func classifyLinux(port string) ConnType {
	if strings.Contains(port, "ttyUSB") ||
		strings.Contains(port, "ttyACM") {
		return ConnUSB
	}
	if strings.Contains(port, "rfcomm") {
		return ConnBluetooth
	}
	return ConnOther
}
