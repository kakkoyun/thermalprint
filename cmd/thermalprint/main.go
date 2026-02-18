// Command thermalprint sends ESC/POS commands to thermal printers
// over serial, USB Printer Class, or CUPS connections.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/kakkoyun/thermalprint/escpos"
	"github.com/kakkoyun/thermalprint/transport"
)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "thermalprint: %v\n", err)
		os.Exit(1)
	}
}

// run is the real entry point, separated from main for testability.
// It parses flags, dispatches to subcommands, and returns errors
// rather than calling os.Exit directly.
func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	if len(args) == 0 {
		return usageError()
	}

	switch args[0] {
	case "discover":
		return cmdDiscover(stdout)
	case "print":
		return cmdPrint(args[1:], stdin, stderr)
	case "test":
		return cmdTest(args[1:], stderr)
	case "help", "--help", "-h":
		fmt.Fprint(stdout, usageText())
		return nil
	default:
		return fmt.Errorf("unknown command %q, run 'thermalprint help' for usage", args[0])
	}
}

// printFlags holds the shared flags for the print and test commands.
type printFlags struct {
	device      string
	baud        int
	transport   string
	cupsPrinter string
	bold        bool
	size        int
	align       string
	cut         bool
	noInit      bool
	file        string
}

func (f *printFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&f.device, "device", "", "serial device path (default: auto-detect)")
	fs.StringVar(&f.device, "d", "", "serial device path (shorthand)")
	fs.IntVar(&f.baud, "baud", transport.DefaultBaud, "baud rate")
	fs.IntVar(&f.baud, "b", transport.DefaultBaud, "baud rate (shorthand)")
	fs.StringVar(&f.transport, "transport", "auto", "transport: auto, serial, usb, cups")
	fs.StringVar(&f.transport, "t", "auto", "transport (shorthand)")
	fs.StringVar(&f.cupsPrinter, "cups-printer", "", "CUPS queue name (required for -t cups)")
	fs.BoolVar(&f.bold, "bold", false, "print in bold")
	fs.IntVar(&f.size, "size", 1, "text size multiplier (1-8)")
	fs.StringVar(&f.align, "align", "left", "alignment: left, center, right")
	fs.BoolVar(&f.cut, "cut", false, "cut paper after printing")
	fs.BoolVar(&f.noInit, "no-init", false, "skip printer init (for multi-part prints)")
	fs.StringVar(&f.file, "f", "", "file to print")
}

func (f *printFlags) alignment() (escpos.Alignment, error) {
	switch strings.ToLower(f.align) {
	case "left", "l":
		return escpos.AlignLeft, nil
	case "center", "c":
		return escpos.AlignCenter, nil
	case "right", "r":
		return escpos.AlignRight, nil
	default:
		return 0, fmt.Errorf("invalid alignment %q, use left/center/right", f.align)
	}
}

// openPrinter resolves the transport and returns a connected Printer
// along with a cleanup function. Transport selection:
//   - "auto": try USB Printer Class → Bluetooth serial → CUPS
//   - "serial": use -d device path (or auto-detect serial port)
//   - "usb": use USB Printer Class via gousb (requires sudo on macOS)
//   - "cups": use CUPS raw queue via lp (requires --cups-printer)
func openPrinter(f *printFlags) (*escpos.Printer, func() error, error) {
	var conn io.WriteCloser
	var err error

	switch strings.ToLower(f.transport) {
	case "serial":
		conn, err = openSerial(f)
	case "usb":
		conn, err = transport.OpenUSB(transport.USBConfig{})
	case "cups":
		if f.cupsPrinter == "" {
			return nil, nil, fmt.Errorf("cups transport requires --cups-printer flag")
		}
		conn, err = transport.OpenCUPS(f.cupsPrinter)
	case "auto", "":
		conn, err = openAuto(f)
	default:
		return nil, nil, fmt.Errorf("unknown transport %q, use auto/serial/usb/cups", f.transport)
	}
	if err != nil {
		return nil, nil, fmt.Errorf("open printer (%s transport): %w", f.transport, err)
	}

	p := escpos.New(conn)
	return p, conn.Close, nil
}

func openSerial(f *printFlags) (io.WriteCloser, error) {
	device := f.device
	if device == "" {
		d, err := transport.AutoDetect()
		if err != nil {
			return nil, fmt.Errorf("auto-detect serial device: %w", err)
		}
		device = d
	}
	return transport.OpenSerial(transport.SerialConfig{
		Device:   device,
		BaudRate: f.baud,
	})
}

// openAuto tries transports in priority order:
// 1. Explicit device path (serial)
// 2. USB Printer Class (if available)
// 3. Auto-detected serial port (USB serial or Bluetooth)
// 4. CUPS (if --cups-printer is set)
func openAuto(f *printFlags) (io.WriteCloser, error) {
	// If a device path is given, use serial directly
	if f.device != "" {
		return openSerial(f)
	}

	// Try USB Printer Class first; fall through on failure
	// since the device may not be USB.
	if conn, err := transport.OpenUSB(transport.USBConfig{}); err == nil {
		return conn, nil
	}

	// Try auto-detected serial port; fall through on failure.
	if device, err := transport.AutoDetect(); err == nil {
		if conn, err := transport.OpenSerial(transport.SerialConfig{
			Device:   device,
			BaudRate: f.baud,
		}); err == nil {
			return conn, nil
		}
	}

	// Try CUPS if printer name is provided
	if f.cupsPrinter != "" {
		return transport.OpenCUPS(f.cupsPrinter)
	}

	return nil, fmt.Errorf("no printer found (try -t serial/usb/cups or -d /dev/...)")
}

// applyFormatting sets bold, size, and alignment based on flags.
func applyFormatting(p *escpos.Printer, f *printFlags) error {
	align, err := f.alignment()
	if err != nil {
		return err
	}

	if f.bold {
		if err := p.Bold(true); err != nil {
			return fmt.Errorf("apply bold formatting: %w", err)
		}
	}

	if f.size != 1 {
		if f.size < 1 || f.size > escpos.MaxSizeMultiplier {
			return fmt.Errorf("size %d out of range 1-%d", f.size, escpos.MaxSizeMultiplier)
		}
		if err := p.Size(uint8(f.size), uint8(f.size)); err != nil {
			return fmt.Errorf("apply size %d formatting: %w", f.size, err)
		}
	}

	if align != escpos.AlignLeft {
		if err := p.Align(align); err != nil {
			return fmt.Errorf("apply %s alignment: %w", f.align, err)
		}
	}

	return nil
}

func cmdDiscover(stdout io.Writer) error {
	printers, err := transport.DiscoverPrinters()
	if err != nil {
		return fmt.Errorf("discover printers: %w", err)
	}

	// Also show serial ports that aren't classified as printers
	serial, err := transport.Discover()
	if err != nil {
		return fmt.Errorf("discover serial ports: %w", err)
	}

	if len(printers) == 0 && len(serial) == 0 {
		fmt.Fprintln(stdout, "No devices found.")
		return nil
	}

	if len(printers) > 0 {
		fmt.Fprintln(stdout, "Printer devices:")
		for _, d := range printers {
			fmt.Fprintf(stdout, "  %s [%s]\n", d.Port, d.Conn)
		}
	}

	// Show other serial ports for reference
	var others []transport.DeviceInfo
	for _, d := range serial {
		if d.Conn == transport.ConnOther {
			others = append(others, d)
		}
	}
	if len(others) > 0 {
		fmt.Fprintln(stdout, "Other serial ports:")
		for _, d := range others {
			fmt.Fprintf(stdout, "  %s\n", d.Port)
		}
	}

	return nil
}

func cmdPrint(args []string, stdin io.Reader, stderr io.Writer) error {
	var f printFlags
	fs := flag.NewFlagSet("print", flag.ContinueOnError)
	fs.SetOutput(stderr)
	f.register(fs)

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parse print flags: %w", err)
	}

	// Determine text source: flag -f, positional args, or stdin
	var text string
	switch {
	case f.file != "":
		data, err := os.ReadFile(f.file)
		if err != nil {
			return fmt.Errorf("read file: %w", err)
		}
		text = string(data)
	case fs.NArg() > 0:
		text = strings.Join(fs.Args(), " ")
	default:
		// Read from stdin (supports piping)
		data, err := io.ReadAll(stdin)
		if err != nil {
			return fmt.Errorf("read stdin: %w", err)
		}
		text = string(data)
	}

	if text == "" {
		return fmt.Errorf("no text to print")
	}

	p, cleanup, err := openPrinter(&f)
	if err != nil {
		return err
	}
	defer func() { _ = cleanup() }()

	if !f.noInit {
		if err := p.Init(); err != nil {
			return fmt.Errorf("printer init: %w", err)
		}
	}

	if err := applyFormatting(p, &f); err != nil {
		return err
	}

	if err := p.Text(text); err != nil {
		return fmt.Errorf("print text: %w", err)
	}

	if f.cut {
		if err := p.Feed(3); err != nil {
			return fmt.Errorf("paper feed: %w", err)
		}
		if err := p.Cut(); err != nil {
			return fmt.Errorf("paper cut: %w", err)
		}
	}

	return nil
}

// printStep runs a fallible printer operation and records the first error.
// Subsequent calls are no-ops once an error has occurred. This follows
// the "errors are values" pattern from the Go blog.
type printStep struct {
	err error
}

func (s *printStep) do(fn func() error) {
	if s.err != nil {
		return
	}
	s.err = fn()
}

func cmdTest(args []string, stderr io.Writer) error {
	var f printFlags
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(stderr)
	f.register(fs)

	if err := fs.Parse(args); err != nil {
		return fmt.Errorf("parse test flags: %w", err)
	}

	p, cleanup, err := openPrinter(&f)
	if err != nil {
		return err
	}
	defer func() { _ = cleanup() }()

	if err := p.Init(); err != nil {
		return fmt.Errorf("printer init: %w", err)
	}

	s := &printStep{}

	// Header
	s.do(func() error { return p.Align(escpos.AlignCenter) })
	s.do(func() error { return p.Size(2, 2) })
	s.do(func() error { return p.Bold(true) })
	s.do(func() error { return p.Text("THERMALPRINT") })
	s.do(func() error { return p.Size(1, 1) })
	s.do(func() error { return p.Bold(false) })
	s.do(func() error { return p.Text("Test Page") })
	s.do(func() error { return p.Feed(1) })

	// Alignment tests
	s.do(func() error { return p.Align(escpos.AlignLeft) })
	s.do(func() error { return p.Text("Left aligned") })
	s.do(func() error { return p.Align(escpos.AlignCenter) })
	s.do(func() error { return p.Text("Center aligned") })
	s.do(func() error { return p.Align(escpos.AlignRight) })
	s.do(func() error { return p.Text("Right aligned") })
	s.do(func() error { return p.Align(escpos.AlignLeft) })
	s.do(func() error { return p.Feed(1) })

	// Bold test
	s.do(func() error { return p.Bold(true) })
	s.do(func() error { return p.Text("Bold text") })
	s.do(func() error { return p.Bold(false) })

	// Underline test
	s.do(func() error { return p.Underline(true) })
	s.do(func() error { return p.Text("Underlined text") })
	s.do(func() error { return p.Underline(false) })

	// Size tests
	for i := uint8(1); i <= 3 && s.err == nil; i++ {
		s.do(func() error { return p.Size(i, i) })
		s.do(func() error { return p.Text(fmt.Sprintf("Size %d", i)) })
	}
	s.do(func() error { return p.Size(1, 1) })

	// Separator and footer
	s.do(func() error { return p.Feed(1) })
	s.do(func() error { return p.Text("--------------------------------") })
	s.do(func() error { return p.Align(escpos.AlignCenter) })
	s.do(func() error { return p.Text("github.com/kakkoyun/thermalprint") })
	s.do(func() error { return p.Align(escpos.AlignLeft) })

	// Cut
	s.do(func() error { return p.Feed(3) })
	s.do(func() error { return p.Cut() })

	if s.err != nil {
		return fmt.Errorf("test page: %w", s.err)
	}
	return nil
}

func usageText() string {
	return `usage: thermalprint <command> [flags]

Commands:
  discover    List connected printer and serial devices
  print       Print text (from args, file, or stdin)
  test        Print a test page with formatting samples

Transport flags:
  -t, --transport      Transport: auto, serial, usb, cups (default: auto)
  -d, --device         Serial device path (default: auto-detect)
  -b, --baud           Baud rate (default: 9600)
  --cups-printer       CUPS queue name (required for -t cups)

Format flags:
  -f             File to print
  --bold         Print in bold
  --size         Text size multiplier 1-8 (default: 1)
  --align        Alignment: left, center, right (default: left)
  --cut          Cut paper after printing
  --no-init      Skip printer init

Examples:
  thermalprint discover
  thermalprint print "Hello World" --cut
  thermalprint print -d /dev/cu.BlueToothPrinter "Hello Bluetooth"
  sudo thermalprint print -t usb "Hello USB"
  thermalprint print -t cups --cups-printer USB_Portable_Printer "Hello CUPS"
  thermalprint print -f receipt.txt --cut
  echo "Piped text" | thermalprint print --cut

Note: USB transport requires sudo on macOS (kernel driver detach)
      CUPS transport requires a configured raw queue (lp -o raw)
`
}

func usageError() error {
	return fmt.Errorf("no command specified\n\n%s", usageText())
}
