package escpos

import (
	"fmt"
	"io"
)

// Printer sends ESC/POS commands to a thermal printer via an io.Writer.
// All methods return errors rather than panicking, so callers can
// decide how to handle write failures (e.g., USB disconnect).
type Printer struct {
	w io.Writer
}

// New creates a Printer that writes ESC/POS commands to w.
// The writer is typically a serial port, but can be any io.Writer
// (useful for testing with bytes.Buffer).
func New(w io.Writer) *Printer {
	return &Printer{w: w}
}

// Init resets the printer to its default state (ESC @).
// Call this before starting a new print job to clear any
// leftover formatting from a previous session.
func (p *Printer) Init() error {
	return p.write(ESC, cmdInit)
}

// LineFeed sends a single line feed character.
func (p *Printer) LineFeed() error {
	return p.write(LF)
}

// Feed advances the paper by n lines (ESC d n).
func (p *Printer) Feed(lines uint8) error {
	if lines == 0 {
		return nil
	}
	return p.write(ESC, cmdFeed, lines)
}

// Cut performs a partial cut with paper feed (GS V 66 n).
// The 0x42 (66) subcommand tells the printer to feed n dots
// before cutting — most printers need a small feed to position
// the cut below the last printed line.
func (p *Printer) Cut() error {
	return p.write(GS, cmdCut, 0x42, 0x00)
}

// write is a helper that sends raw bytes to the underlying writer.
func (p *Printer) write(data ...byte) error {
	_, err := p.w.Write(data)
	if err != nil {
		return fmt.Errorf("escpos write: %w", err)
	}
	return nil
}

// writeBytes sends a byte slice to the underlying writer.
func (p *Printer) writeBytes(data []byte) error {
	_, err := p.w.Write(data)
	if err != nil {
		return fmt.Errorf("escpos write: %w", err)
	}
	return nil
}
