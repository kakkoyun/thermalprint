package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRunDiscover(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"discover"}, nil, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run([discover], ...) = %v, want nil", err)
	}
}

func TestRunHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	err := run([]string{"help"}, nil, &stdout, &stderr)
	if err != nil {
		t.Fatalf("run([help], ...) = %v, want nil", err)
	}
	if !strings.Contains(stdout.String(), "thermalprint") {
		t.Errorf("help output missing 'thermalprint', got: %s", stdout.String())
	}
}

func TestRunErrors(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		stdin      string
		wantSubstr string
	}{
		{
			name:       "no args",
			args:       nil,
			wantSubstr: "no command specified",
		},
		{
			name:       "unknown command",
			args:       []string{"invalid"},
			wantSubstr: "unknown command",
		},
		{
			name:  "print with bad device",
			args:  []string{"print", "-d", "/dev/nonexistent"},
			stdin: "test text",
		},
		{
			name:       "print with no text",
			args:       []string{"print", "-d", "/dev/nonexistent"},
			stdin:      "",
			wantSubstr: "no text",
		},
		{
			name:       "unknown transport",
			args:       []string{"print", "-t", "invalid"},
			stdin:      "test text",
			wantSubstr: "unknown transport",
		},
		{
			name:       "cups without printer name",
			args:       []string{"print", "-t", "cups"},
			stdin:      "test text",
			wantSubstr: "cups-printer",
		},
		{
			name:  "serial with bad device",
			args:  []string{"print", "-t", "serial", "-d", "/dev/nonexistent"},
			stdin: "test text",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			stdin := strings.NewReader(tt.stdin)
			err := run(tt.args, stdin, &stdout, &stderr)
			if err == nil {
				t.Fatalf("run(%v, ...) = nil, want error", tt.args)
			}
			if tt.wantSubstr != "" && !strings.Contains(err.Error(), tt.wantSubstr) {
				t.Errorf("run(%v, ...) error = %q, want substring %q", tt.args, err.Error(), tt.wantSubstr)
			}
		})
	}
}

func TestUsageContainsKeywords(t *testing.T) {
	text := usageText()

	for _, keyword := range []string{"--transport", "--cups-printer", "usb", "cups", "sudo"} {
		if !strings.Contains(text, keyword) {
			t.Errorf("usageText() missing %q", keyword)
		}
	}
}
