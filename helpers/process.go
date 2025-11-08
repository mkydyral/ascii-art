package helpers

import (
	"strings"
)

func ProcessInput(input string) string {
	return strings.ReplaceAll(input, "\\n", "\n")
}
