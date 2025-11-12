package helpers

import (
	"fmt"
	"os"
	"strings"
)

func LoadBanner(filename string) (map[rune][]string, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", filename, err)
	}

	//Handles different operating system line endings
	normalizedContent := strings.ReplaceAll(string(content), "\r\n", "\n")
	normalizedContent = strings.ReplaceAll(normalizedContent, "\r", "\n")

	lines := strings.Split(normalizedContent, "\n")

	banner := make(map[rune][]string)

	for ascii := 32; ascii <= 126; ascii++ {
		char := rune(ascii)

		startLine := (ascii - 32) * 9

		if startLine+8 >= len(lines) {
			return nil, fmt.Errorf("banner file %s is incomplete: expected at least %d lines, got %d",
				filename, startLine+9, len(lines))
		}

		artLines := make([]string, 8)
		for i := 0; i < 8; i++ {
			artLines[i] = lines[startLine+1+i]
		}

		banner[char] = artLines
	}

	return banner, nil
}
