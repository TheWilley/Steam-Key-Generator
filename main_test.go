package main

import (
	"bytes"
	"io"
	"os"
	"strings"
	"testing"
)

/*
	We only get a 96.8% coverage (go test -cover) due to the exclution of "main".
	It consists of a singular line:

	-----
	os.Exit(parseCliArgs(os.Stdout, os.Stderr))
	-----

	As such, there is nothing to test for, so we may well consider coverage at 100%.

	A more detailed view can be generated:

	-----
	go test -coverprofile=coverage.out
	go tool cover -html=coverage.out
	-----

	I expect all but the main function to be highlighted green.
*/

// --- generateIntSequence ---

func TestGenerateIntSequence(t *testing.T) {
	start, end := 65, 68

	got, err := generateIntSequence(start, end)
	if err != nil {
		t.Errorf("Unexpected error: %v", err)
	}

	if len(got) != 3 {
		t.Errorf("Expected length 3, got %d", len(got))
	}

	if got[0] != 65 || got[2] != 67 {
		t.Errorf("Sequence values incorrect, got %v", got)
	}
}

func TestGenerateIntSequence_Errors(t *testing.T) {
	tests := []struct {
		name  string
		start int
		end   int
	}{
		{"Start higher than end", 6, 3},
		{"Start same as end", 5, 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := generateIntSequence(tt.start, tt.end)

			if err == nil {
				t.Errorf("Test %s: expected an error but got nil", tt.name)
			}
		})
	}
}

// --- newSteamKey ---

func TestNewSteamKey(t *testing.T) {
	charset := "ABCDE12345"

	tests := []struct {
		name           string
		genType        string
		expectedLength int // Including hyphens
		expectedParts  int
	}{
		{"Standard Key", "standard", 17, 3}, // 15 chars + 2 hyphens
		{"Extended Key", "extended", 29, 5}, // 25 chars + 4 hyphens
		{"Special Key", "special", 15, 1},   // 15 chars + 0 hyphens
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			key, err := newSteamKey(tt.genType, charset)
			if err != nil {
				t.Fatalf("Failed to generate %s: %v", tt.genType, err)
			}

			if len(key) != tt.expectedLength {
				t.Errorf("Expected length %d, got %d", tt.expectedLength, len(key))
			}

			parts := len(strings.Split(key, "-"))
			if parts != tt.expectedParts {
				t.Errorf("Expected %d sections, got %d", tt.expectedParts, parts)
			}
		})
	}
}

func TestNewSteamKey_Errors(t *testing.T) {
	tests := []struct {
		name    string
		genType string
		charset string
	}{
		{"Empty charset - standard", "standard", ""},
		{"Empty charset", "extended", ""},
		{"Empty charset", "special", ""},
		{"Unknown generation type", "Unknown", "ABC"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := newSteamKey(tt.genType, tt.charset)

			if err == nil {
				t.Errorf("Test %s: expected an error but got nil", tt.name)
			}
		})
	}
}

// --- generateRandomKey ---

func TestGenerateRandomKey_Errors(t *testing.T) {
	tests := []struct {
		name     string
		length   int
		sections int
		charset  string
	}{
		{"Zero length", 0, 1, "ABC"},
		{"Zero sections", 1, 0, "ABC"},
		{"Negative length", -5, 1, "ABC"},
		{"Empty charset", 10, 2, ""},
		{"Undividable", 10, 3, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := generateRandomKey(tt.charset, tt.length, tt.sections)

			if err == nil {
				t.Errorf("Test %s: expected an error but got nil", tt.name)
			}
		})
	}
}

// --- generateCharset ---

func TestGenerateCharset(t *testing.T) {
	charset := generateCharset()
	expected := "ABCDEFGHIJKLMNOPQRSTUVWXY012345678"

	if charset != expected {
		t.Errorf("Incorrect charset, expected %s, got %s", expected, charset)
	}
}

// --- runesToString ---

func TestRunesToString(t *testing.T) {
	runes := []int{119, 38, 81, 54, 36, 109, 95, 43, 122, 50, 71, 33}
	expected := "w&Q6$m_+z2G!"
	got := runesToString(runes)

	if got != expected {
		t.Errorf("Expected ascii string %s, got %s", expected, got)
	}
}

// --- run ---

func TestRun(t *testing.T) {
	buf := new(bytes.Buffer)

	args := []string{"-type", "extended"}

	err := run(args, buf)
	if err != nil {
		t.Fatalf("run() failed: %v", err)
	}

	output := buf.String()
	if len(output) == 0 {
		t.Error("expected output but got none")
	}
}

func TestRun_Error(t *testing.T) {
	tests := []struct {
		name   string
		params []string
	}{
		{"Invalid type param", []string{"-type", "blabla"}},
		{"Flag not exist", []string{"-invalid_flag", "blabla"}},
	}

	buf := new(bytes.Buffer)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			args := tt.params
			err := run(args, buf)

			if err == nil {
				t.Errorf("Test %s: expected an error but got nil", tt.name)
			}
		})

	}
}

// --- parseCliArgs ---

func TestParseCliArgs(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"prefix", "-type", "standard"}

	exitCode := parseCliArgs(io.Discard, io.Discard)

	if exitCode != 0 {
		t.Errorf("Expected exit code 0 for valid args, got %d", exitCode)
	}
}

func TestParseCliArgs_Error(t *testing.T) {
	oldArgs := os.Args
	defer func() { os.Args = oldArgs }()
	os.Args = []string{"prefix", "-invalid-flag"}

	exitCode := parseCliArgs(io.Discard, io.Discard)

	if exitCode != 1 {
		t.Errorf("Expected exit code 1 for invalid args, got %d", exitCode)
	}
}
