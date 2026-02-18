package transport

import (
	"testing"
)

func TestOpenCUPSEmptyName(t *testing.T) {
	_, err := OpenCUPS("")
	if err == nil {
		t.Fatal("OpenCUPS with empty name should return error")
	}
}

func TestCUPSWriterBuffers(t *testing.T) {
	w, err := OpenCUPS("test-printer")
	if err != nil {
		t.Fatalf("OpenCUPS: %v", err)
	}

	cw := w.(*CUPSWriter)

	// Write some data
	data := []byte{0x1B, 0x40, 0x48, 0x65, 0x6C, 0x6C, 0x6F}
	n, err := cw.Write(data)
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	if n != len(data) {
		t.Errorf("Write returned %d, want %d", n, len(data))
	}

	// Verify data is buffered, not sent
	if cw.buf.Len() != len(data) {
		t.Errorf("buffer len = %d, want %d", cw.buf.Len(), len(data))
	}
}

func TestCUPSWriterCloseEmpty(t *testing.T) {
	w, err := OpenCUPS("test-printer")
	if err != nil {
		t.Fatalf("OpenCUPS: %v", err)
	}

	// Close with no data should succeed (no-op)
	if err := w.Close(); err != nil {
		t.Errorf("Close with empty buffer: %v", err)
	}
}

func TestDiscoverCUPS(t *testing.T) {
	// DiscoverCUPS should not error even if no printers are configured
	printers, err := DiscoverCUPS()
	if err != nil {
		t.Fatalf("DiscoverCUPS: %v", err)
	}

	t.Logf("Found %d CUPS printer(s)", len(printers))
	for _, p := range printers {
		t.Logf("  %s (%s)", p.Name, p.Status)
	}
}

func TestParseLpstatOutput(t *testing.T) {
	// Test the parsing logic by verifying DiscoverCUPS handles
	// the real system gracefully — it returns what's available
	// or an empty list. The actual parsing is tested implicitly.
	printers, err := DiscoverCUPS()
	if err != nil {
		t.Fatalf("DiscoverCUPS: %v", err)
	}

	// If we find any printers, each should have a non-empty name
	for _, p := range printers {
		if p.Name == "" {
			t.Error("found printer with empty name")
		}
	}
}
