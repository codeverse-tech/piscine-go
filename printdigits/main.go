package main

import "github.com/01-edu/z01"

func main() {
	for p := '0'; p <= '9'; p++ {
		z01.PrintRune(p)
	}
	z01.PrintRune('\n')
}
