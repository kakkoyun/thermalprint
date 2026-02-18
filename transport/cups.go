package transport

import (
	"bytes"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// cupsWriter buffers ESC/POS data and sends it as a single CUPS print
// job on Close(). This is necessary because CUPS expects a complete
// document — it cannot handle streaming writes like serial or USB.
type cupsWriter struct {
	printer string
	buf     bytes.Buffer
}

// OpenCUPS creates a new cupsWriter for the named CUPS printer queue.
// The actual print job is submitted when Close() is called.
func OpenCUPS(printer string) (io.WriteCloser, error) {
	if printer == "" {
		return nil, fmt.Errorf("transport: CUPS printer name is required")
	}

	return &cupsWriter{printer: printer}, nil
}

func (c *cupsWriter) Write(data []byte) (int, error) {
	return c.buf.Write(data)
}

// Close submits the buffered data as a raw print job via lp.
// The -o raw flag tells CUPS to pass data through without filtering,
// which is essential for ESC/POS commands to reach the printer unchanged.
func (c *cupsWriter) Close() error {
	if c.buf.Len() == 0 {
		return nil
	}

	cmd := exec.Command("lp", "-d", c.printer, "-o", "raw")
	cmd.Stdin = &c.buf

	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("transport: cups lp: %w: %s", err, strings.TrimSpace(string(output)))
	}

	return nil
}

// CUPSInfo describes a discovered CUPS printer queue.
type CUPSInfo struct {
	Name   string
	Status string
}

// DiscoverCUPS lists configured CUPS printer queues by parsing lpstat output.
// Returns an empty slice (not an error) if lpstat is not available or
// no printers are configured.
func DiscoverCUPS() ([]CUPSInfo, error) {
	cmd := exec.Command("lpstat", "-p")
	output, err := cmd.Output()
	if err != nil {
		// lpstat not available or no printers — not an error for discovery
		return nil, nil
	}

	return parseLpstatOutput(string(output)), nil
}

// parseLpstatOutput parses the output of "lpstat -p" into CUPS printer info.
func parseLpstatOutput(output string) []CUPSInfo {
	var printers []CUPSInfo
	for line := range strings.SplitSeq(output, "\n") {
		rest, ok := strings.CutPrefix(strings.TrimSpace(line), "printer ")
		if !ok {
			continue
		}

		// Format: "NAME is idle." or "NAME disabled since ..."
		fields := strings.Fields(rest)
		if len(fields) < 2 {
			continue
		}

		name := fields[0]
		status := strings.Join(fields[1:], " ")
		// Clean up the status: remove leading "is " if present
		status = strings.TrimPrefix(status, "is ")
		status = strings.TrimSuffix(status, ".")

		printers = append(printers, CUPSInfo{
			Name:   name,
			Status: status,
		})
	}

	return printers
}
