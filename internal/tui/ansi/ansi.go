package ansi

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// GetStylePrefix extracts ANSI codes from a lipgloss style without the trailing reset.
// This allows styled text to be concatenated without breaking parent background colors.
func GetStylePrefix(s lipgloss.Style) string {
	rendered := s.Render("")
	// Strip trailing SGR reset sequence: \x1b[0m (4 bytes) or \x1b[m (3 bytes).
	// lipgloss v2 uses the shorter form (\x1b[m); both are valid per ANSI spec.
	if len(rendered) >= 4 && rendered[len(rendered)-4:] == "\x1b[0m" {
		return rendered[:len(rendered)-4]
	}
	if len(rendered) >= 3 && rendered[len(rendered)-3:] == "\x1b[m" {
		return rendered[:len(rendered)-3]
	}
	return rendered
}

// Remove all ANSI reset codes
func RemoveReset(s string) string {
	return strings.ReplaceAll(s, "\x1b[m", "")
}

// Remove last ANSI reset code
func RemoveLastReset(s string) string {
	before, _, ok := strings.CutLast(s, "\x1b[m")
	if !ok {
		return s
	}

	return before
}
