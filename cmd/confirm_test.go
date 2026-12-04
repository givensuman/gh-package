package cmd

import (
	"io"
	"strings"
	"testing"
)

func TestConfirm(t *testing.T) {
	for input, want := range map[string]bool{
		"y\n": true, "Y\n": true, " y \r\n": true, "y": true,
		"\n": false, "": false, "n\n": false, "yes please\n": false, "\ny\n": false,
	} {
		got, err := confirm(strings.NewReader(input), io.Discard, "Delete?")
		if err != nil {
			t.Fatalf("confirm(%q): %v", input, err)
		}
		if got != want {
			t.Errorf("confirm(%q) = %v, want %v", input, got, want)
		}
	}
}
