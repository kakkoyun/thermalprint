//go:build integration

package transport

import (
	"testing"
)

// These tests require:
// - A USB thermal printer connected
// - Root/sudo privileges on macOS
// - libusb installed (brew install libusb)
//
// Run with: sudo go test -tags=integration -race ./transport/

func TestDiscoverUSB(t *testing.T) {
	devices, err := DiscoverUSB()
	if err != nil {
		t.Fatalf("DiscoverUSB: %v", err)
	}

	t.Logf("Found %d USB printer device(s)", len(devices))
	for _, d := range devices {
		t.Logf("  %s (VID=%04x PID=%04x, Bus=%d Addr=%d)", d.Desc, d.VID, d.PID, d.Bus, d.Addr)
	}
}

func TestOpenUSBAutoDetect(t *testing.T) {
	w, err := OpenUSB(USBConfig{})
	if err != nil {
		t.Skipf("No USB printer available: %v", err)
	}
	defer w.Close()

	// Write ESC @ (init) to verify the connection works
	_, err = w.Write([]byte{0x1B, 0x40})
	if err != nil {
		t.Fatalf("Write ESC @: %v", err)
	}
	t.Log("Successfully initialized printer via USB")
}

func TestOpenUSBExplicitVIDPID(t *testing.T) {
	// NT-1809DD: VID=0x0416, PID=0x5011
	w, err := OpenUSB(USBConfig{VID: 0x0416, PID: 0x5011})
	if err != nil {
		t.Skipf("NT-1809DD not available: %v", err)
	}
	defer w.Close()

	_, err = w.Write([]byte{0x1B, 0x40})
	if err != nil {
		t.Fatalf("Write ESC @: %v", err)
	}
	t.Log("Successfully opened NT-1809DD by VID/PID")
}
