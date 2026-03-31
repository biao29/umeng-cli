package output

import "github.com/mattn/go-runewidth"

// DisplayWidth returns the display width of a string, accounting for CJK characters.
func DisplayWidth(s string) int {
	return runewidth.StringWidth(s)
}

// Truncate truncates a string to maxWidth display columns, adding "..." if truncated.
func Truncate(s string, maxWidth int) string {
	if DisplayWidth(s) <= maxWidth {
		return s
	}
	target := maxWidth - 3
	if target <= 0 {
		return "..."
	}
	w := 0
	for i, r := range s {
		rw := runewidth.RuneWidth(r)
		if w+rw > target {
			return s[:i] + "..."
		}
		w += rw
	}
	return s
}

// PadRight pads a string with spaces to the given display width.
func PadRight(s string, width int) string {
	sw := DisplayWidth(s)
	if sw >= width {
		return s
	}
	padding := make([]byte, width-sw)
	for i := range padding {
		padding[i] = ' '
	}
	return s + string(padding)
}
