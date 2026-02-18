// Package escpos implements the ESC/POS thermal printer command protocol.
// It provides a high-level API for sending text formatting, alignment,
// and paper control commands to any io.Writer-backed printer connection.
package escpos

// ESC/POS command bytes.
// Reference: Epson ESC/POS Application Programming Guide
const (
	// Control characters
	LF  byte = 0x0A // Line feed
	CR  byte = 0x0D // Carriage return
	ESC byte = 0x1B // Escape
	GS  byte = 0x1D // Group separator

	// Printer commands (second byte after ESC/GS prefix)
	cmdInit      byte = 0x40 // ESC @ — Initialize printer
	cmdBold      byte = 0x45 // ESC E n — Bold on/off
	cmdUnderline byte = 0x2D // ESC - n — Underline on/off
	cmdAlign     byte = 0x61 // ESC a n — Justification
	cmdFeed      byte = 0x64 // ESC d n — Feed n lines
	cmdCharSize  byte = 0x21 // GS ! n — Character size
	cmdCut       byte = 0x56 // GS V m — Cut paper
)

// Alignment controls text justification.
type Alignment byte

const (
	AlignLeft   Alignment = 0x00
	AlignCenter Alignment = 0x01
	AlignRight  Alignment = 0x02
)

// MaxSizeMultiplier is the largest scaling factor for character width/height.
// ESC/POS encodes width in the high nibble and height in the low nibble
// of a single byte, so both max out at 8 (encoded as 0-7).
const MaxSizeMultiplier = 8
