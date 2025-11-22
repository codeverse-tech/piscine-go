package main

import "github.com/01-edu/z01"

func main() {
	for charact := 'a'; charact <= 'z'; charact++ {
		z01.PrintRune(charact)
	}
	z01.PrintRune('\n')
}
