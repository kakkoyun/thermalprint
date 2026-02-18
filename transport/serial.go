package transport

import (
	"cmp"
	"fmt"
	"io"

	"go.bug.st/serial"
)

// DefaultBaud is the standard baud rate for most ESC/POS thermal printers.
const DefaultBaud = 9600

// SerialConfig holds connection parameters for a serial port.
type SerialConfig struct {
	Device   string
	BaudRate int
}

// serialPort wraps a serial.Port to implement io.WriteCloser.
// The go.bug.st/serial library returns its own Port interface,
// which already satisfies io.ReadWriteCloser, but we wrap it
// for clarity and to keep our transport API simple.
type serialPort struct {
	port   serial.Port
	device string
}

// OpenSerial opens a serial connection to a thermal printer.
// If cfg.BaudRate is 0, DefaultBaud is used.
func OpenSerial(cfg SerialConfig) (io.WriteCloser, error) {
	if cfg.Device == "" {
		return nil, fmt.Errorf("transport: device path is required")
	}

	mode := &serial.Mode{
		BaudRate: cmp.Or(cfg.BaudRate, DefaultBaud),
		DataBits: 8,
		Parity:   serial.NoParity,
		StopBits: serial.OneStopBit,
	}

	port, err := serial.Open(cfg.Device, mode)
	if err != nil {
		return nil, fmt.Errorf("transport: open %s: %w", cfg.Device, err)
	}

	return &serialPort{port: port, device: cfg.Device}, nil
}

func (s *serialPort) Write(data []byte) (int, error) {
	n, err := s.port.Write(data)
	if err != nil {
		return n, fmt.Errorf("transport: serial write %s: %w", s.device, err)
	}
	return n, nil
}

func (s *serialPort) Close() error {
	if err := s.port.Close(); err != nil {
		return fmt.Errorf("transport: serial close %s: %w", s.device, err)
	}
	return nil
}
