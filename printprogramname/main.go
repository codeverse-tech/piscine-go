package main

import "fmt"

func main() {
    x := 5
    if x > 10 {  // Correct 'if' statement inside the function
        fmt.Println("x is greater than 10")
    } else {
        fmt.Println("x is less than or equal to 10")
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
