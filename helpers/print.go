package helpers

import (
	"fmt"
	"strings"
)

func PrintAsciiArt(input string, banner map[rune][]string) {
	if input == "" {
		return
	}

	lines := strings.Split(input, "\n")

	for lineIndex, line := range lines {
		if line == "" {
			fmt.Println()
			continue
		}

		for height := 0; height < 8; height++ {
			for _, char := range line {
				artLines, exists := banner[char]
				if !exists {
					if spaceArt, exists := banner[' ']; exists {
						fmt.Print(spaceArt[height])
					}
					continue
				}
				fmt.Print(artLines[height])
			}
			fmt.Println()
		}

		if lineIndex < len(lines)-1 {
			fmt.Println()
		}
	}
}
