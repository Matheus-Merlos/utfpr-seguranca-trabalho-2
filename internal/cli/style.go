package cli

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func FormatStatusLine(label, status string, width int) string {
	runeCount := utf8.RuneCountInString(label)
	dotsCount := width - runeCount - len(status) - 2
	if dotsCount < 1 {
		dotsCount = 1
	}

	return fmt.Sprintf("✓ %s %s %s", label, strings.Repeat(".", dotsCount), status)
}
