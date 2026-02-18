package escpos_test

import (
	"bytes"
	"errors"
	"testing"

	"github.com/kakkoyun/thermalprint/escpos"
)

func TestText(t *testing.T) {
	var buf bytes.Buffer
	p := escpos.New(&buf)

	if err := p.Text("Hello"); err != nil {
		t.Fatalf("Text: %v", err)
	}

	want := []byte("Hello\n")
	if got := buf.Bytes(); !bytes.Equal(got, want) {
		t.Errorf("Text bytes = %x, want %x", got, want)
	}
}

func TestBold(t *testing.T) {
	tests := []struct {
		name string
		on   bool
		want []byte
	}{
		{"enable", true, []byte{0x1B, 0x45, 0x01}},
		{"disable", false, []byte{0x1B, 0x45, 0x00}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			p := escpos.New(&buf)

			if err := p.Bold(tt.on); err != nil {
				t.Fatalf("Bold(%v): %v", tt.on, err)
			}

			if got := buf.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("Bold(%v) = %x, want %x", tt.on, got, tt.want)
			}
		})
	}
}

func TestUnderline(t *testing.T) {
	tests := []struct {
		name string
		on   bool
		want []byte
	}{
		{"enable", true, []byte{0x1B, 0x2D, 0x01}},
		{"disable", false, []byte{0x1B, 0x2D, 0x00}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			p := escpos.New(&buf)

			if err := p.Underline(tt.on); err != nil {
				t.Fatalf("Underline(%v): %v", tt.on, err)
			}

			if got := buf.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("Underline(%v) = %x, want %x", tt.on, got, tt.want)
			}
		})
	}
}

func TestSize(t *testing.T) {
	tests := []struct {
		name    string
		w, h    uint8
		want    []byte
		wantErr bool
	}{
		{
			name: "1x1 (default)",
			w:    1, h: 1,
			want: []byte{0x1D, 0x21, 0x00},
		},
		{
			name: "2x2",
			w:    2, h: 2,
			want: []byte{0x1D, 0x21, 0x11},
		},
		{
			name: "8x8 (max)",
			w:    8, h: 8,
			want: []byte{0x1D, 0x21, 0x77},
		},
		{
			name: "3x1 (wide)",
			w:    3, h: 1,
			want: []byte{0x1D, 0x21, 0x20},
		},
		{
			name: "1x4 (tall)",
			w:    1, h: 4,
			want: []byte{0x1D, 0x21, 0x03},
		},
		{
			name: "width zero",
			w:    0, h: 1,
			wantErr: true,
		},
		{
			name: "height zero",
			w:    1, h: 0,
			wantErr: true,
		},
		{
			name: "width too large",
			w:    9, h: 1,
			wantErr: true,
		},
		{
			name: "height too large",
			w:    1, h: 9,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			p := escpos.New(&buf)

			err := p.Size(tt.w, tt.h)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Size(%d, %d) = nil, want error", tt.w, tt.h)
				}
				return
			}
			if err != nil {
				t.Fatalf("Size(%d, %d): %v", tt.w, tt.h, err)
			}

			if got := buf.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("Size(%d, %d) = %x, want %x", tt.w, tt.h, got, tt.want)
			}
		})
	}
}

func TestAlign(t *testing.T) {
	tests := []struct {
		name  string
		align escpos.Alignment
		want  []byte
	}{
		{"left", escpos.AlignLeft, []byte{0x1B, 0x61, 0x00}},
		{"center", escpos.AlignCenter, []byte{0x1B, 0x61, 0x01}},
		{"right", escpos.AlignRight, []byte{0x1B, 0x61, 0x02}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			p := escpos.New(&buf)

			if err := p.Align(tt.align); err != nil {
				t.Fatalf("Align(%d): %v", tt.align, err)
			}

			if got := buf.Bytes(); !bytes.Equal(got, tt.want) {
				t.Errorf("Align(%d) = %x, want %x", tt.align, got, tt.want)
			}
		})
	}
}

// errWriter is a writer that always returns an error, for testing error paths.
type errWriter struct{}

func (errWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

func TestWriteError(t *testing.T) {
	p := escpos.New(errWriter{})

	tests := []struct {
		name string
		fn   func() error
	}{
		{"Init", p.Init},
		{"Text", func() error { return p.Text("hello") }},
		{"Bold", func() error { return p.Bold(true) }},
		{"Underline", func() error { return p.Underline(true) }},
		{"Cut", p.Cut},
		{"LineFeed", p.LineFeed},
		{"Align", func() error { return p.Align(escpos.AlignCenter) }},
		{"Size", func() error { return p.Size(2, 2) }},
		{"Feed", func() error { return p.Feed(1) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.fn(); err == nil {
				t.Errorf("%s() on errWriter = nil, want error", tt.name)
			}
		})
	}
}
