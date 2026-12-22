package main

import (
	"os"

	"golang.org/x/term"
)

const defaultRenderWidth = 80

// terminalWidth returns stdout's terminal width, falling back to 80 columns
// when the width cannot be determined.
func terminalWidth() int {
	return terminalWidthUsing(term.GetSize)
}

func terminalWidthUsing(getSize func(int) (width, height int, err error)) int {
	width, _, err := getSize(int(os.Stdout.Fd()))
	if err != nil || width <= 0 {
		return defaultRenderWidth
	}
	return width
}
