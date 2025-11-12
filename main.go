package main

import (
	"ascii-art/helpers"
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) < 2 {
		return
	}

	input := os.Args[1]

	bannerName := "standard"
	if len(os.Args) >= 3 {
		bannerName = os.Args[2]
	}

	bannerPath := filepath.Join("banners", bannerName+".txt")

	if _, err := os.Stat(bannerPath); os.IsNotExist(err) {
		fmt.Println("Available banners: standard, shadow, thinkertoy")
		return
	}

	banner, err := helpers.LoadBanner(bannerPath)
	if err != nil {
		fmt.Println("Error loading banner:", err)
		return
	}

	// In main.go, after loading banner:
	processedInput := helpers.ProcessInput(input)
	expandedInput := helpers.ExpandTabs(processedInput, 4)

	// Use pixel-based wrapping that works for all banners
	wrappedInput := helpers.WrapByPixelWidth(expandedInput, banner)

	helpers.PrintAsciiArt(wrappedInput, banner)
}
