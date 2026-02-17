package escpos

import "fmt"

// Text prints a string followed by a line feed.
// The string is sent as raw bytes — the printer uses its built-in
// character table (typically CP437 or similar) for rendering.
func (p *Printer) Text(s string) error {
	if err := p.writeBytes([]byte(s)); err != nil {
		return err
	}
	return p.LineFeed()
}

// Bold enables or disables bold printing (ESC E n).
// When on=true, the printer strikes each dot twice with a slight
// horizontal offset, producing thicker characters.
func (p *Printer) Bold(on bool) error {
	return p.write(ESC, cmdBold, boolByte(on))
}

// Underline enables or disables underline printing (ESC - n).
// The printer draws a line below each character.
func (p *Printer) Underline(on bool) error {
	return p.write(ESC, cmdUnderline, boolByte(on))
}

// Size sets the character width and height multipliers (GS ! n).
// Both w and h must be in the range 1-8. The ESC/POS encoding
// packs both into a single byte: high nibble = (width-1),
// low nibble = (height-1).
func (p *Printer) Size(w, h uint8) error {
	if w == 0 || w > MaxSizeMultiplier {
		return fmt.Errorf("escpos: width %d out of range 1-%d", w, MaxSizeMultiplier)
	}
	if h == 0 || h > MaxSizeMultiplier {
		return fmt.Errorf("escpos: height %d out of range 1-%d", h, MaxSizeMultiplier)
	}
	n := ((w - 1) << 4) | (h - 1)
	return p.write(GS, cmdCharSize, n)
}

// Align sets text justification (ESC a n).
func (p *Printer) Align(a Alignment) error {
	return p.write(ESC, cmdAlign, byte(a))
}

// boolByte converts a boolean to the ESC/POS convention: 1=on, 0=off.
func boolByte(b bool) byte {
	if b {
		return 0x01
	}
	return 0x00
}
