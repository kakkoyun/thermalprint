package transport

import (
	"fmt"
	"io"

	"github.com/google/gousb"
)

// Known USB Vendor/Product IDs for thermal printers.
// The YC3121 chip in the Netum NT-1809DD uses VID 0x0416, PID 0x5011.
var knownPrinterIDs = []struct {
	VID  gousb.ID
	PID  gousb.ID
	Desc string
}{
	{0x0416, 0x5011, "Netum NT-1809DD (YC3121)"},
}

// USBConfig holds connection parameters for a USB Printer Class device.
type USBConfig struct {
	VID         uint16 // USB Vendor ID (0 = auto-detect)
	PID         uint16 // USB Product ID (0 = auto-detect)
	Interface   int    // bInterfaceNumber (default 0)
	OutEndpoint int    // OUT endpoint address (default 0x03)
}

// USBDeviceInfo describes a discovered USB Printer Class device.
type USBDeviceInfo struct {
	VID  uint16
	PID  uint16
	Desc string
	Bus  int
	Addr int
}

// usbWriter wraps gousb resources and implements io.WriteCloser.
// Resources must be released in reverse acquisition order:
// endpoint (implicit) → interface → config → device → context.
type usbWriter struct {
	ctx   *gousb.Context
	dev   *gousb.Device
	cfg   *gousb.Config
	intf  *gousb.Interface
	epOut *gousb.OutEndpoint
}

// OpenUSB opens a USB Printer Class device for writing ESC/POS data.
// On macOS, this requires root privileges because the kernel's
// AppleUSBPrinter driver claims the device; gousb must detach it.
func OpenUSB(ucfg USBConfig) (io.WriteCloser, error) {
	ctx := gousb.NewContext()

	vid := gousb.ID(ucfg.VID)
	pid := gousb.ID(ucfg.PID)

	var dev *gousb.Device
	var err error

	if vid != 0 && pid != 0 {
		dev, err = openByID(ctx, vid, pid)
	} else {
		dev, err = openKnownPrinter(ctx)
	}
	if err != nil {
		_ = ctx.Close()
		return nil, err
	}

	// Auto-detach kernel driver so we can claim the interface.
	// On macOS the AppleUSBPrinter kext typically holds this device.
	_ = dev.SetAutoDetach(true) // Best-effort; not all platforms support it

	ifNum := ucfg.Interface
	epAddr := ucfg.OutEndpoint
	if epAddr == 0 {
		epAddr = 0x03
	}

	cfg, err := dev.Config(1)
	if err != nil {
		_ = dev.Close()
		_ = ctx.Close()
		return nil, fmt.Errorf("transport: usb config 1: %w", err)
	}

	intf, err := cfg.Interface(ifNum, 0)
	if err != nil {
		_ = cfg.Close()
		_ = dev.Close()
		_ = ctx.Close()
		return nil, fmt.Errorf("transport: usb interface %d: %w", ifNum, err)
	}

	epOut, err := intf.OutEndpoint(epAddr)
	if err != nil {
		intf.Close()
		_ = cfg.Close()
		_ = dev.Close()
		_ = ctx.Close()
		return nil, fmt.Errorf("transport: usb endpoint 0x%02x: %w", epAddr, err)
	}

	return &usbWriter{
		ctx:   ctx,
		dev:   dev,
		cfg:   cfg,
		intf:  intf,
		epOut: epOut,
	}, nil
}

func (u *usbWriter) Write(data []byte) (int, error) {
	n, err := u.epOut.Write(data)
	if err != nil {
		return n, fmt.Errorf("transport: usb write: %w", err)
	}
	return n, nil
}

func (u *usbWriter) Close() error {
	// Release in reverse order to avoid resource leaks.
	// Interface.Close() has no return value in gousb.
	u.intf.Close()
	if err := u.cfg.Close(); err != nil {
		_ = u.dev.Close()
		_ = u.ctx.Close()
		return fmt.Errorf("transport: usb close config: %w", err)
	}
	if err := u.dev.Close(); err != nil {
		_ = u.ctx.Close()
		return fmt.Errorf("transport: usb close device: %w", err)
	}
	if err := u.ctx.Close(); err != nil {
		return fmt.Errorf("transport: usb close context: %w", err)
	}
	return nil
}

// DiscoverUSB enumerates USB devices matching known thermal printer VID/PIDs.
// Requires libusb access — on macOS this typically needs root.
func DiscoverUSB() ([]USBDeviceInfo, error) {
	ctx := gousb.NewContext()
	defer func() { _ = ctx.Close() }()

	var found []USBDeviceInfo

	for _, known := range knownPrinterIDs {
		devs, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
			return desc.Vendor == known.VID && desc.Product == known.PID
		})
		for _, d := range devs {
			found = append(found, USBDeviceInfo{
				VID:  uint16(known.VID),
				PID:  uint16(known.PID),
				Desc: known.Desc,
				Bus:  d.Desc.Bus,
				Addr: d.Desc.Address,
			})
			_ = d.Close()
		}
		if err != nil {
			// Non-fatal: permission errors are expected without root
			continue
		}
	}

	return found, nil
}

func openByID(ctx *gousb.Context, vid, pid gousb.ID) (*gousb.Device, error) {
	devs, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		return desc.Vendor == vid && desc.Product == pid
	})
	if err != nil {
		for _, d := range devs {
			_ = d.Close()
		}
		return nil, fmt.Errorf("transport: usb enumerate: %w", err)
	}
	if len(devs) == 0 {
		return nil, fmt.Errorf("transport: no USB device found with VID=%04x PID=%04x", vid, pid)
	}

	// Use the first match, close the rest
	for _, d := range devs[1:] {
		_ = d.Close()
	}
	return devs[0], nil
}

func openKnownPrinter(ctx *gousb.Context) (*gousb.Device, error) {
	for _, known := range knownPrinterIDs {
		dev, err := openByID(ctx, known.VID, known.PID)
		if err == nil {
			return dev, nil
		}
	}
	return nil, fmt.Errorf("transport: no known USB thermal printer found")
}
