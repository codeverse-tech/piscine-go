package piscine

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !validBase(base) {
		z01.PrintRune('N')
		z01.PrintRune('V')
		return
	}

	if nbr < 0 {
		z01.PrintRune('-')
		nbr = -nbr
	}

	b := len(base)
	printRecursive(nbr, base, b)
}

func printRecursive(n int, base string, b int) {
	if n >= b {
		printRecursive(n/b, base, b)
	}
	z01.PrintRune(rune(base[n%b]))
}

func validBase(base string) bool {
	if len(base) < 2 {
		return false
	}
	for i := 0; i < len(base); i++ {
		if base[i] == '+' || base[i] == '-' {
			return false
		}
		for j := i + 1; j < len(base); j++ {
			if base[i] == base[j] {
				return false
			}
		}
	}
	return true
}
