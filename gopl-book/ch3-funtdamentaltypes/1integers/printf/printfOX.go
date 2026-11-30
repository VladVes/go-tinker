package main

import "fmt"

var (
	o = 0666
	x = int64(0xdeadbeef)
)

func printfOX() {
	fmt.Printf("%[1]d, %[1]o, %#[1]o\n", o)
	fmt.Printf("%[1]d, %[1]x, %#[1]X\n", x)
}
