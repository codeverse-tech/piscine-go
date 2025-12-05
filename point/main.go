package main

import "github.com/01-edu/z01"

type point struct {
	x int
	y int
}

func setPoint(ptr *point) {
	ptr.x = 42
	ptr.y = 21
}

var digits = [10]rune{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}

func emit(r rune) {
	z01.PrintRune(r)
}

func printNumber(n int) {
	if n == 0 {
		emit(digits[0])
		return
	}
	if n < 0 {
		emit('-')
		n = -n
	}
	if n >= 10 {
		printNumber(n / 10)
	}
	emit(digits[n%10])
}

func printStr(s string) {
	for _, r := range s {
		emit(r)
	}
}

func main() {
	points := &point{}
	setPoint(points)
	printStr("x = ")
	printNumber(points.x)
	printStr(", y = ")
	printNumber(points.y)
	emit('\n')
}
