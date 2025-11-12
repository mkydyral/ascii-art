package test

import (
	"ascii-art/helpers"
	"testing"
)

func TestCountLines(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected int
	}{
		{
			name:     "Empty string",
			input:    "",
			expected: 0,
		},
		{
			name:     "No newlines",
			input:    "Hello World",
			expected: 1,
		},
		{
			name:     "Single newline",
			input:    "Hello\nWorld",
			expected: 2,
		},
		{
			name:     "Multiple newlines",
			input:    "A\nB\nC",
			expected: 3,
		},
		{
			name:     "Consecutive newlines",
			input:    "Hello\n\nWorld",
			expected: 3,
		},
		{
			name:     "3 empty lines",
			input:    "\n\n\n",
			expected: 3,
		},
		{
			name:     "Mixed newlines",
			input:    "asbubaskbndisnaisdl\n\nfashbdisa\n\n\nbifbs\nsahbdfuasd\n",
			expected: 36,
		},
		{
			name:     "With tabs and newlines",
			input:    "bfdzf\tzdfbsd\nsdvnasnvd\t\nsjdvnsaivn\n",
			expected: 25,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := helpers.CountLines(tt.input)
			if result != tt.expected {
				t.Errorf("CountLines(%q) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}
