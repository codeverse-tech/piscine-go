package main

import (
	"os"

	"github.com/01-edu/z01"
)

func expect(t *testing.T, got, want interface{}) {
    if !reflect.DeepEqual(got, want) {
        t.Fatalf("expected %v, got %v", want, got)  // This triggers panic in case of failure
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
