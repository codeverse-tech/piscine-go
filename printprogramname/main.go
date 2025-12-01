package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	name := os.Args[0] // full path or executable name

	// Find last slash '/'
	lastSlash := -1
	for i, ch := range name {
		if ch == '/' {
			lastSlash = i
		}
	}

	// Extract program name
	if lastSlash != -1 {
		name = name[lastSlash+1:]
	}

	// Print program name using z01.PrintRune
	for _, ch := range name {
		z01.PrintRune(ch)
	}
	z01.PrintRune('\n')
}
