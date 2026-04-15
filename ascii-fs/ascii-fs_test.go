package main

import (
	"testing"
)

func TestGenerateASCII_NotEmpty(t *testing.T) {
	banner := loadBanner("standard")

	result := generateASCII("A", banner)

	if result == "" {
		t.Error("Expected output, got empty")
	}
}

func TestGenerateASCII_NewLine(t *testing.T) {
	banner := loadBanner("standard")

	result := generateASCII("A\\nB", banner)

	if len(result) == 0 {
		t.Error("Expected output with newline")
	}
}

func TestGenerateASCII_EmptyInput(t *testing.T) {
	banner := loadBanner("standard")

	result := generateASCII("", banner)

	if result != "\n" {
		t.Errorf("Expected newline, got %q", result)
	}
}
