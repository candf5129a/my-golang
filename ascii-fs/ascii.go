package main

import "strings"

// Generate ASCII output (TEST THIS)
func generateASCII(text string, banner []string) string {
	var result string

	lines := strings.Split(text, "\\n")

	for _, line := range lines {

		if line == "" {
			result += "\n"
			continue
		}

		for row := 0; row < 8; row++ {
			for _, ch := range line {
				index := (int(ch) - 32) * 9
				result += banner[index+row]
			}
			result += "\n"
		}
	}

	return result
}
