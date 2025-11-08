package main

import (
	"fmt"
	"os"
	"path/filepath"

	"ascii-art/helpers"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run . <string> [banner]")
		return
	}

	input := os.Args[1]

	bannerName := "standard"
	if len(os.Args) >= 3 {
		bannerName = os.Args[2]
	}

	bannerPath := filepath.Join("banners", bannerName+".txt")

	if _, err := os.Stat(bannerPath); os.IsNotExist(err) {
		fmt.Printf("Error: Banner file '%s' not found\n", bannerPath)
		return
	}

	banner, err := helpers.LoadBanner(bannerPath)
	if err != nil {
		fmt.Println("Error loading banner:", err)
		return
	}

	processedInput := helpers.ProcessInput(input)
	helpers.PrintAsciiArt(processedInput, banner)
}
