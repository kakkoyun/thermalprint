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

func TestRunPrintNoDevice(t *testing.T) {
	// Print with text but no device connected should fail at device detection.
	var stderr bytes.Buffer
	stdin := strings.NewReader("test text")
	err := run([]string{"print"}, stdin, &stderr)
	if err == nil {
		t.Fatal("print without device should return error")
	}
	// Should fail at auto-detect or serial open, not at parsing
	t.Logf("Expected error: %v", err)
}
