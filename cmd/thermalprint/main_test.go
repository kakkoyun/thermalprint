package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunDiscover(t *testing.T) {
	var stderr bytes.Buffer
	err := run([]string{"discover"}, nil, &stderr)
	if err != nil {
		t.Fatalf("run discover: %v", err)
	}
}

func TestRunNoArgs(t *testing.T) {
	var stderr bytes.Buffer
	err := run(nil, nil, &stderr)
	if err == nil {
		t.Fatal("run with no args should return error")
	}
	if !strings.Contains(err.Error(), "usage") {
		t.Errorf("error should contain usage, got: %v", err)
	}
}

func TestRunHelp(t *testing.T) {
	var stderr bytes.Buffer
	err := run([]string{"help"}, nil, &stderr)
	if err == nil {
		t.Fatal("help should return usage error")
	}
	if !strings.Contains(err.Error(), "thermalprint") {
		t.Errorf("help error should contain 'thermalprint', got: %v", err)
	}
}

func TestRunUnknownCommand(t *testing.T) {
	var stderr bytes.Buffer
	err := run([]string{"invalid"}, nil, &stderr)
	if err == nil {
		t.Fatal("unknown command should return error")
	}
	if !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("error should mention unknown command, got: %v", err)
	}
}

func TestRunPrintBadDevice(t *testing.T) {
	// Print with an explicit non-existent device should fail at serial open.
	var stderr bytes.Buffer
	stdin := strings.NewReader("test text")
	err := run([]string{"print", "-d", "/dev/nonexistent"}, stdin, &stderr)
	if err == nil {
		t.Fatal("print with bad device should return error")
	}
	t.Logf("Expected error: %v", err)
}

func TestRunPrintNoText(t *testing.T) {
	// Print with empty stdin and no args should fail with "no text to print".
	var stderr bytes.Buffer
	stdin := strings.NewReader("")
	err := run([]string{"print", "-d", "/dev/nonexistent"}, stdin, &stderr)
	if err == nil {
		t.Fatal("print with no text should return error")
	}
	if !strings.Contains(err.Error(), "no text") {
		t.Errorf("error should mention no text, got: %v", err)
	}
}
