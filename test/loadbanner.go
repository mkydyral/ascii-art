package test

import (
	"ascii-art/helpers"
	"testing"
)

func TestLoadBanner(t *testing.T) {
	tests := []struct {
		name     string
		filename string
		wantErr  bool
	}{
		{
			name:     "Standard banner",
			filename: "../banners/standard.txt",
			wantErr:  false,
		},
		{
			name:     "Shadow banner",
			filename: "../banners/shadow.txt",
			wantErr:  false,
		},
		{
			name:     "Thinkertoy banner",
			filename: "../banners/thinkertoy.txt",
			wantErr:  false,
		},
		{
			name:     "Non-existent file",
			filename: "nonexistent.txt",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			banner, err := helpers.LoadBanner(tt.filename)

			if tt.wantErr {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			// expected number of characters (95: from space to tilde)
			if len(banner) != 95 {
				t.Errorf("Expected 95 characters, got %d", len(banner))
			}

			// Test if the characters have 8 lines
			testChars := []rune{'A', 'a', '0', '!', ' '}
			for _, char := range testChars {
				art, exists := banner[char]
				if !exists {
					t.Errorf("Character %c not found in banner", char)
					continue
				}
				if len(art) != 8 {
					t.Errorf("Character %c should have 8 lines, got %d", char, len(art))
				}
			}
		})
	}
}
