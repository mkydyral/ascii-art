package helpers

import "strings"

// Newline after 190 pixels width
func WrapByPixelWidth(text string, banner map[rune][]string) string {
	const maxPixelWidth = 190

	if text == "" {
		return text
	}

	var result strings.Builder
	currentLine := ""
	currentPixelWidth := 0

	for _, char := range text {
		charWidth := getCharWidth(char, banner)

		if currentPixelWidth+charWidth > maxPixelWidth && currentLine != "" {
			result.WriteString(currentLine + "\n")
			currentLine = string(char)
			currentPixelWidth = charWidth
		} else {
			currentLine += string(char)
			currentPixelWidth += charWidth
		}
	}

	if currentLine != "" {
		result.WriteString(currentLine)
	}

	return result.String()
}

func getCharWidth(char rune, banner map[rune][]string) int {
	if art, exists := banner[char]; exists && len(art) > 0 {
		return len(art[0])
	}
	// Default width if character not found
	return 6
}
