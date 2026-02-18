package transport

import (
	"cmp"
	"fmt"
	"io"

	"github.com/google/gousb"
)

// knownPrinterIDs is a read-only table of recognized thermal printer USB IDs.
var knownPrinterIDs = [...]struct {
	vid  gousb.ID
	pid  gousb.ID
	desc string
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
func OpenUSB(cfg USBConfig) (io.WriteCloser, error) {
	ctx := gousb.NewContext()

	vid := gousb.ID(cfg.VID)
	pid := gousb.ID(cfg.PID)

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

	// Detach kernel driver (e.g., macOS AppleUSBPrinter kext) so we can
	// claim the interface. Ignored on platforms that don't support it.
	_ = dev.SetAutoDetach(true)

	ok := false
	defer func() {
		if !ok {
			_ = dev.Close()
			_ = ctx.Close()
		}
	}()

	ifNum := cfg.Interface
	epAddr := cmp.Or(cfg.OutEndpoint, 0x03)

	usbCfg, err := dev.Config(1)
	if err != nil {
		return nil, fmt.Errorf("transport: usb config 1: %w", err)
	}
	defer func() {
		if !ok {
			_ = usbCfg.Close()
		}
	}()

	intf, err := usbCfg.Interface(ifNum, 0)
	if err != nil {
		return nil, fmt.Errorf("transport: usb interface %d: %w", ifNum, err)
	}
	defer func() {
		if !ok {
			intf.Close() // gousb.Interface.Close() has no return value
		}
	}()

	epOut, err := intf.OutEndpoint(epAddr)
	if err != nil {
		return nil, fmt.Errorf("transport: usb endpoint 0x%02x: %w", epAddr, err)
	}

	ok = true
	return &usbWriter{
		ctx:   ctx,
		dev:   dev,
		cfg:   usbCfg,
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
			return desc.Vendor == known.vid && desc.Product == known.pid
		})
		for _, d := range devs {
			found = append(found, USBDeviceInfo{
				VID:  uint16(known.vid),
				PID:  uint16(known.pid),
				Desc: known.desc,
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
		dev, err := openByID(ctx, known.vid, known.pid)
		if err == nil {
			return dev, nil
		}
	}
	return nil, fmt.Errorf("transport: no known USB thermal printer found")
}
