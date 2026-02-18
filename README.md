# thermalprint

A Go CLI for sending ESC/POS commands to 58mm thermal receipt printers over Bluetooth, USB, or CUPS.

Built for the **Netum NT-1809DD** but should work with any ESC/POS-compatible thermal printer.

## Features

- **Multiple transports**: Bluetooth serial, USB Printer Class (via libusb), CUPS raw queue
- **Auto-detection**: Finds printers automatically across all transport types
- **Text formatting**: Bold, underline, alignment, size multipliers (1-8x)
- **Input sources**: Arguments, files, or stdin (pipe-friendly)
- **Paper control**: Line feed, paper cut

## Install

Requires Go 1.25+ and libusb (for USB transport):

```bash
brew install libusb  # macOS, needed for USB transport only

go install github.com/kakkoyun/thermalprint/cmd/thermalprint@latest
```

Or build from source:

```bash
git clone https://github.com/kakkoyun/thermalprint.git
cd thermalprint
make build
```

## Usage

```bash
# Discover connected printers
thermalprint discover

# Print text (auto-detect printer)
thermalprint print "Hello World" --cut

# Print via Bluetooth
thermalprint print -d /dev/cu.BlueToothPrinter "Hello Bluetooth" --cut

# Print via USB (requires sudo on macOS)
sudo thermalprint print -t usb "Hello USB" --cut

# Print via CUPS queue
thermalprint print -t cups --cups-printer MyPrinter "Hello CUPS" --cut

# Print from file
thermalprint print -f receipt.txt --cut

# Pipe from stdin
echo "Piped text" | thermalprint print --cut

# Print a test page
thermalprint test -d /dev/cu.BlueToothPrinter

# With formatting
thermalprint print --bold --size 2 --align center "BIG BOLD CENTER" --cut
```

### claude-receipts integration

Print Claude Code session receipts on thermal paper:

```bash
npx claude-receipts generate --output console | thermalprint print -d /dev/cu.BlueToothPrinter --cut
```

This can be automated via a Claude Code `SessionEnd` hook in `~/.claude/settings.json`.

## Transport Details

| Transport | Flag | Root needed | Notes |
|-----------|------|-------------|-------|
| Bluetooth serial | `-t serial -d /dev/cu.BlueToothPrinter` | No | Pair in System Settings first |
| USB Printer Class | `-t usb` | Yes (macOS) | Kernel driver detach requires sudo |
| CUPS queue | `-t cups --cups-printer NAME` | No | Requires configured CUPS queue |
| Auto-detect | `-t auto` (default) | Varies | Tries USB > Bluetooth > CUPS |

### USB on macOS

The NT-1809DD uses a YC3121 chip that presents as USB Printer Class (not USB serial). macOS claims it via the `AppleUSBPrinter` kext, so direct USB access requires root to detach the kernel driver. Bluetooth is the recommended transport for everyday use.

## Project Structure

```
thermalprint/
├── cmd/thermalprint/    CLI entry point and subcommands
├── escpos/              ESC/POS protocol: commands, text formatting
└── transport/           Serial, USB, CUPS transports and discovery
```

## Development

```bash
make test       # Run tests with race detection
make lint       # Run golangci-lint
make build      # Build binary
make verify     # Full verification (vet + lint + test)
make clean      # Remove binary
```

## License

[MIT](LICENSE)
