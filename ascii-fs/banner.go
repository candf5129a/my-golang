package main

import (
	"bufio"
	"fmt"
	"os"
)

// Load banner file
func loadBanner(name string) []string {
	file, err := os.Open(name + ".txt")
	if err != nil {
		fmt.Println("Banner not found")
		os.Exit(1)
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}
