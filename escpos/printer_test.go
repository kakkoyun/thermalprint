package escpos_test

import (
	"bytes"
	"testing"

	"github.com/kakkoyun/thermalprint/escpos"
)

func TestInit(t *testing.T) {
	var buf bytes.Buffer
	p := escpos.New(&buf)

	if err := p.Init(); err != nil {
		t.Fatalf("Init: %v", err)
	}

	want := []byte{0x1B, 0x40}
	if got := buf.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("Init bytes = %x, want %x", got, want)
	}
}

func TestLineFeed(t *testing.T) {
	var buf bytes.Buffer
	p := escpos.New(&buf)

	if err := p.LineFeed(); err != nil {
		t.Fatalf("LineFeed: %v", err)
	}

	want := []byte{0x0A}
	if got := buf.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("LineFeed bytes = %x, want %x", got, want)
	}
}

func TestFeed(t *testing.T) {
	tests := []struct {
		name  string
		lines uint8
		want  []byte
	}{
		{
			name:  "zero lines is noop",
			lines: 0,
			want:  nil,
		},
		{
			name:  "one line",
			lines: 1,
			want:  []byte{0x1B, 0x64, 0x01},
		},
		{
			name:  "five lines",
			lines: 5,
			want:  []byte{0x1B, 0x64, 0x05},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			p := escpos.New(&buf)

			if err := p.Feed(tt.lines); err != nil {
				t.Fatalf("Feed(%d): %v", tt.lines, err)
			}

			if got := buf.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("Feed(%d) = %x, want %x", tt.lines, got, tt.want)
			}
		})
	}
}

func TestCut(t *testing.T) {
	var buf bytes.Buffer
	p := escpos.New(&buf)

	if err := p.Cut(); err != nil {
		t.Fatalf("Cut: %v", err)
	}

	// GS V 66 0 — partial cut with zero feed
	want := []byte{0x1D, 0x56, 0x42, 0x00}
	if got := buf.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("Cut bytes = %x, want %x", got, want)
	}
}
