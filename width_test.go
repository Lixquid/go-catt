package main

import (
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestTerminalWidthUsing(t *testing.T) {
	tests := []struct {
		name  string
		width int
		err   error
		want  int
	}{
		{name: "terminal", width: 132, want: 132},
		{name: "error", err: errors.New("not a terminal"), want: defaultRenderWidth},
		{name: "zero width", width: 0, want: defaultRenderWidth},
		{name: "negative width", width: -1, want: defaultRenderWidth},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getSize := func(int) (int, int, error) {
				return tt.width, 24, tt.err
			}
			if got := terminalWidthUsing(getSize); got != tt.want {
				t.Errorf("terminalWidthUsing() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRenderMarkdownWidth(t *testing.T) {
	t.Setenv("CATT_COLOR", "no")
	const width = 120
	var buf strings.Builder
	content := strings.Repeat("word ", 40)
	if err := renderMarkdownWithWidth(content, &buf, width); err != nil {
		t.Fatal(err)
	}

	got := maxRenderedLineWidth(buf.String())
	if got <= defaultRenderWidth || got > width {
		t.Errorf("maximum line width = %d, want greater than %d and at most %d", got, defaultRenderWidth, width)
	}
}

func TestRenderCSVWidth(t *testing.T) {
	t.Setenv("CATT_COLOR", "no")
	const width = 120
	var buf strings.Builder
	content := "name,description\nalice," + strings.Repeat("word ", 40) + "\n"
	if err := renderCSVWithWidth(content, &buf, width); err != nil {
		t.Fatal(err)
	}

	got := maxRenderedLineWidth(buf.String())
	if got <= defaultRenderWidth || got > width {
		t.Errorf("maximum line width = %d, want greater than %d and at most %d", got, defaultRenderWidth, width)
	}
}

func maxRenderedLineWidth(s string) int {
	width := 0
	for _, line := range strings.Split(s, "\n") {
		if lineWidth := ansi.StringWidth(line); lineWidth > width {
			width = lineWidth
		}
	}
	return width
}
