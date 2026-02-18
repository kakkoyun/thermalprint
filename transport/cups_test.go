package transport

import (
	"testing"
)

func TestOpenCUPSEmptyName(t *testing.T) {
	_, err := OpenCUPS("")
	if err == nil {
		t.Fatal("OpenCUPS(\"\") = nil, want error for empty printer name")
	}
}

func TestCUPSWriterBuffers(t *testing.T) {
	w, err := OpenCUPS("test-printer")
	if err != nil {
		t.Fatalf("OpenCUPS(\"test-printer\") = %v, want nil", err)
	}

	// Write some data and verify byte count
	data := []byte{0x1B, 0x40, 0x48, 0x65, 0x6C, 0x6C, 0x6F}
	n, err := w.Write(data)
	if err != nil {
		t.Fatalf("Write() = %v, want nil", err)
	}
	if n != len(data) {
		t.Errorf("Write() returned %d, want %d", n, len(data))
	}
}

func TestCUPSWriterCloseEmpty(t *testing.T) {
	w, err := OpenCUPS("test-printer")
	if err != nil {
		t.Fatalf("OpenCUPS(\"test-printer\") = %v, want nil", err)
	}

	// Close with no data should succeed (no-op)
	if err := w.Close(); err != nil {
		t.Errorf("Close() with empty buffer = %v, want nil", err)
	}
}

func TestDiscoverCUPS(t *testing.T) {
	// DiscoverCUPS should not error even if no printers are configured
	printers, err := DiscoverCUPS()
	if err != nil {
		t.Fatalf("DiscoverCUPS() = %v, want nil", err)
	}

	t.Logf("Found %d CUPS printer(s)", len(printers))
	for _, p := range printers {
		t.Logf("  %s (%s)", p.Name, p.Status)
	}
}

func TestParseLpstatOutput(t *testing.T) {
	tests := []struct {
		name   string
		output string
		want   []CUPSInfo
	}{
		{
			name:   "single idle printer",
			output: "printer MyPrinter is idle.\n",
			want:   []CUPSInfo{{Name: "MyPrinter", Status: "idle"}},
		},
		{
			name:   "disabled printer",
			output: "printer OldPrinter disabled since Mon 01 Jan 2024\n",
			want:   []CUPSInfo{{Name: "OldPrinter", Status: "disabled since Mon 01 Jan 2024"}},
		},
		{
			name:   "multiple printers",
			output: "printer A is idle.\nprinter B disabled since today\n",
			want: []CUPSInfo{
				{Name: "A", Status: "idle"},
				{Name: "B", Status: "disabled since today"},
			},
		},
		{
			name:   "empty output",
			output: "",
			want:   nil,
		},
		{
			name:   "non-printer lines only",
			output: "system default destination: MyPrinter\n",
			want:   nil,
		},
		{
			name:   "malformed printer line",
			output: "printer \n",
			want:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseLpstatOutput(tt.output)
			if len(got) != len(tt.want) {
				t.Fatalf("parseLpstatOutput() returned %d printers, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i].Name != tt.want[i].Name {
					t.Errorf("printers[%d].Name = %q, want %q", i, got[i].Name, tt.want[i].Name)
				}
				if got[i].Status != tt.want[i].Status {
					t.Errorf("printers[%d].Status = %q, want %q", i, got[i].Status, tt.want[i].Status)
				}
			}
		})
	}
}
