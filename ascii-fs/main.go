package main

import (
	"fmt"
	"os"
)

func main() {

	if len(os.Args) < 2 || len(os.Args) > 3 {
		fmt.Println("Usage: go run . \"text\" [banner]")
		return
	}

	text := os.Args[1]

	bannerName := "standard"
	if len(os.Args) == 3 {
		bannerName = os.Args[2]
	}

	banner := loadBanner(bannerName)

	output := generateASCII(text, banner)
	fmt.Print(output)
}
