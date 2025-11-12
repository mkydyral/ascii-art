package helpers

import "strings"

func CountLines(input string) int {
	if input == "" {
		return 0
	}

	lines := strings.Split(input, "\n")

	if input[len(input)-1] == '\n' {
		return len(lines) - 1
	}

	return len(lines)
}
