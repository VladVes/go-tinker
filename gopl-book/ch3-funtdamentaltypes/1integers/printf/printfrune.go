package main

import "fmt"

var (
	ascii   = 'a'
	unicode = '★'
	newline = '\n'
)

func printfrune() {
	fmt.Printf("%[1]d, %[1]c, %[1]q\n", ascii)
	fmt.Printf("%[1]d, %[1]c, %[1]q\n", unicode)
	fmt.Printf("%[1]d, %[1]c, %[1]q\n", newline)
}
