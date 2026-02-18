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
	if err := run(os.Args[1:], os.Stdin, os.Stderr); err != nil {
		fmt.Fprintf(os.Stderr, "thermalprint: %v\n", err)
		os.Exit(1)
	}
}

// run is the real entry point, separated from main for testability.
// It parses flags, dispatches to subcommands, and returns errors
// rather than calling os.Exit directly.
func run(args []string, stdin io.Reader, stderr io.Writer) error {
	if len(args) == 0 {
		return usageError()
	}

	switch args[0] {
	case "discover":
		return cmdDiscover(stderr)
	case "print":
		return cmdPrint(args[1:], stdin, stderr)
	case "test":
		return cmdTest(args[1:], stderr)
	case "help", "--help", "-h":
		return usageError()
	default:
		return fmt.Errorf("unknown command %q, run 'thermalprint help' for usage", args[0])
	}
}

// printFlags holds the shared flags for the print and test commands.
type printFlags struct {
	device string
	baud   int
	bold   bool
	size   int
	align  string
	cut    bool
	noInit bool
	file   string
}

func (f *printFlags) register(fs *flag.FlagSet) {
	fs.StringVar(&f.device, "device", "", "serial device path (default: auto-detect)")
	fs.StringVar(&f.device, "d", "", "serial device path (shorthand)")
	fs.IntVar(&f.baud, "baud", transport.DefaultBaud, "baud rate")
	fs.IntVar(&f.baud, "b", transport.DefaultBaud, "baud rate (shorthand)")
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

// openPrinter resolves the device path and returns a connected Printer
// along with a cleanup function.
func openPrinter(f *printFlags) (*escpos.Printer, func() error, error) {
	device := f.device
	if device == "" {
		d, err := transport.AutoDetect()
		if err != nil {
			return nil, nil, err
		}
		device = d
	}

	conn, err := transport.OpenSerial(transport.SerialConfig{
		Device:   device,
		BaudRate: f.baud,
	})
	if err != nil {
		return nil, nil, err
	}

	p := escpos.New(conn)
	return p, conn.Close, nil
}

// applyFormatting sets bold, size, and alignment based on flags.
func applyFormatting(p *escpos.Printer, f *printFlags) error {
	align, err := f.alignment()
	if err != nil {
		return err
	}

	if f.bold {
		if err := p.Bold(true); err != nil {
			return err
		}
	}

	if f.size != 1 {
		if err := p.Size(uint8(f.size), uint8(f.size)); err != nil {
			return err
		}
	}

	if align != escpos.AlignLeft {
		if err := p.Align(align); err != nil {
			return err
		}
	}

	return nil
}

func cmdDiscover(_ io.Writer) error {
	devices, err := transport.Discover()
	if err != nil {
		return err
	}

	if len(devices) == 0 {
		fmt.Println("No serial devices found.")
		return nil
	}

	fmt.Println("Serial devices:")
	for _, d := range devices {
		tag := ""
		if d.Conn != transport.ConnOther {
			tag = fmt.Sprintf(" [%s]", d.Conn)
		}
		fmt.Printf("  %s%s\n", d.Port, tag)
	}
	return nil
}

func cmdPrint(args []string, stdin io.Reader, stderr io.Writer) error {
	var f printFlags
	fs := flag.NewFlagSet("print", flag.ContinueOnError)
	fs.SetOutput(stderr)
	f.register(fs)

	if err := fs.Parse(args); err != nil {
		return err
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
	defer cleanup()

	if !f.noInit {
		if err := p.Init(); err != nil {
			return err
		}
	}

	if err := applyFormatting(p, &f); err != nil {
		return err
	}

	if err := p.Text(text); err != nil {
		return err
	}

	if f.cut {
		if err := p.Feed(3); err != nil {
			return err
		}
		if err := p.Cut(); err != nil {
			return err
		}
	}

	return nil
}

func cmdTest(args []string, stderr io.Writer) error {
	var f printFlags
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(stderr)
	f.register(fs)

	if err := fs.Parse(args); err != nil {
		return err
	}

	p, cleanup, err := openPrinter(&f)
	if err != nil {
		return err
	}
	defer cleanup()

	if err := p.Init(); err != nil {
		return err
	}

	// Header
	if err := p.Align(escpos.AlignCenter); err != nil {
		return err
	}
	if err := p.Size(2, 2); err != nil {
		return err
	}
	if err := p.Bold(true); err != nil {
		return err
	}
	if err := p.Text("THERMALPRINT"); err != nil {
		return err
	}
	if err := p.Size(1, 1); err != nil {
		return err
	}
	if err := p.Bold(false); err != nil {
		return err
	}
	if err := p.Text("Test Page"); err != nil {
		return err
	}
	if err := p.Feed(1); err != nil {
		return err
	}

	// Alignment tests
	if err := p.Align(escpos.AlignLeft); err != nil {
		return err
	}
	if err := p.Text("Left aligned"); err != nil {
		return err
	}
	if err := p.Align(escpos.AlignCenter); err != nil {
		return err
	}
	if err := p.Text("Center aligned"); err != nil {
		return err
	}
	if err := p.Align(escpos.AlignRight); err != nil {
		return err
	}
	if err := p.Text("Right aligned"); err != nil {
		return err
	}
	if err := p.Align(escpos.AlignLeft); err != nil {
		return err
	}
	if err := p.Feed(1); err != nil {
		return err
	}

	// Bold test
	if err := p.Bold(true); err != nil {
		return err
	}
	if err := p.Text("Bold text"); err != nil {
		return err
	}
	if err := p.Bold(false); err != nil {
		return err
	}

	// Underline test
	if err := p.Underline(true); err != nil {
		return err
	}
	if err := p.Text("Underlined text"); err != nil {
		return err
	}
	if err := p.Underline(false); err != nil {
		return err
	}

	// Size tests
	for i := uint8(1); i <= 3; i++ {
		if err := p.Size(i, i); err != nil {
			return err
		}
		if err := p.Text(fmt.Sprintf("Size %d", i)); err != nil {
			return err
		}
	}
	if err := p.Size(1, 1); err != nil {
		return err
	}

	// Separator
	if err := p.Feed(1); err != nil {
		return err
	}
	if err := p.Text("--------------------------------"); err != nil {
		return err
	}
	if err := p.Align(escpos.AlignCenter); err != nil {
		return err
	}
	if err := p.Text("github.com/kakkoyun/thermalprint"); err != nil {
		return err
	}
	if err := p.Align(escpos.AlignLeft); err != nil {
		return err
	}

	// Cut
	if err := p.Feed(3); err != nil {
		return err
	}
	return p.Cut()
}

func usageError() error {
	return fmt.Errorf(`usage: thermalprint <command> [flags]

Commands:
  discover    List connected serial devices
  print       Print text (from args, file, or stdin)
  test        Print a test page with formatting samples

Print flags:
  -d, --device   Serial device path (default: auto-detect)
  -b, --baud     Baud rate (default: 9600)
  -f             File to print
  --bold         Print in bold
  --size         Text size multiplier 1-8 (default: 1)
  --align        Alignment: left, center, right (default: left)
  --cut          Cut paper after printing
  --no-init      Skip printer init

Examples:
  thermalprint discover
  thermalprint print "Hello World" --cut
  thermalprint print -f receipt.txt --cut
  echo "Piped text" | thermalprint print --cut
  npx claude-receipts generate --output console | thermalprint print --cut`)
}
