package helpers

import (
	"fmt"
	"strings"
)

func PrintAsciiArt(input string, banner map[rune][]string) {
	if input == "" {
		return
	}

	if strings.Trim(input, "\n") == "" {
		fmt.Print(input[1:])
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
					continue
				}

				fmt.Print(artLines[height])
			}

			fmt.Println()
		}

		_ = lineIndex
	}
}
