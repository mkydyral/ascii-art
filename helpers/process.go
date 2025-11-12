package helpers

import (
	"strings"
)

func ProcessInput(input string) string {
	// Process all escape sequences
	processed := strings.ReplaceAll(input, "\\n", "\n")
	processed = strings.ReplaceAll(processed, "\\t", "\t")
	processed = strings.ReplaceAll(processed, "\\\\", "\\")
	processed = strings.ReplaceAll(processed, "\\\"", "\"")

	return processed
}

func ExpandTabs(input string, tabWidth int) string {
	if tabWidth <= 0 {
		tabWidth = 4
	}

	var result strings.Builder
	column := 0

	for _, char := range input {
		switch char {
		case '\t':
			spacesNeeded := tabWidth - (column % tabWidth)
			result.WriteString(strings.Repeat(" ", spacesNeeded))
			column += spacesNeeded
		case '\n':
			result.WriteRune(char)
			column = 0
		default:
			result.WriteRune(char)
			column++
		}
	}

	return result.String()
}
