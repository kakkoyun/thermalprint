// Package transport provides connection backends for thermal printers,
// including serial (USB/Bluetooth), USB Printer Class, and CUPS.
// It also provides device discovery and auto-detection.
package transport

import (
	"fmt"
	"runtime"
	"strings"

	"go.bug.st/serial"
)

// ConnType describes how a device connects to the host.
type ConnType string

const (
	ConnUSB        ConnType = "USB"        // USB serial adapter (CH340, CP210x)
	ConnUSBPrinter ConnType = "USBPrinter" // USB Printer Class (YC3121, direct)
	ConnBluetooth  ConnType = "Bluetooth"  // Bluetooth serial (rfcomm, SPP)
	ConnCUPS       ConnType = "CUPS"       // CUPS print queue
	ConnOther      ConnType = "Other"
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

	devices := make([]DeviceInfo, 0, len(ports))
	for _, port := range ports {
		devices = append(devices, DeviceInfo{Port: port, Conn: classifyPort(port)})
	}
	return devices, nil
}

// DiscoverPrinters returns devices that are likely thermal printers:
// USB Printer Class devices, USB serial adapters, Bluetooth serial ports,
// and CUPS printer queues. Filters out debug consoles, dial-in (tty.)
// ports, and other non-printer serial ports.
func DiscoverPrinters() ([]DeviceInfo, error) {
	var printers []DeviceInfo

	// USB discovery may fail without root privileges; non-fatal for discovery.
	usbDevices, _ := DiscoverUSB()
	for _, d := range usbDevices {
		printers = append(printers, DeviceInfo{
			Port: fmt.Sprintf("usb:%04x:%04x", d.VID, d.PID),
			Conn: ConnUSBPrinter,
		})
	}

	// Serial enumeration failure is non-fatal; return whatever was found so far.
	all, err := Discover()
	if err != nil {
		return printers, nil
	}
	for _, d := range all {
		if d.Conn == ConnUSB || d.Conn == ConnBluetooth {
			printers = append(printers, d)
		}
	}

	// CUPS may not be installed; non-fatal for discovery.
	cupsQueues, _ := DiscoverCUPS()
	for _, q := range cupsQueues {
		printers = append(printers, DeviceInfo{
			Port: fmt.Sprintf("cups:%s", q.Name),
			Conn: ConnCUPS,
		})
	}

	return printers, nil
}

// AutoDetect returns the first likely printer device found.
// Priority: USB Printer Class → USB serial → Bluetooth → CUPS.
func AutoDetect() (string, error) {
	printers, err := DiscoverPrinters()
	if err != nil {
		return "", err
	}
	if len(printers) == 0 {
		return "", fmt.Errorf("transport: no printer devices found")
	}

	// Priority order: USBPrinter > USB serial > Bluetooth > CUPS
	priority := []ConnType{ConnUSBPrinter, ConnUSB, ConnBluetooth, ConnCUPS}
	for _, ct := range priority {
		for _, d := range printers {
			if d.Conn == ct {
				return d.Port, nil
			}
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

	// tty.* ports and other non-printer cu.* ports (debug consoles, etc.)
	// are not classified as printer transports.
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
