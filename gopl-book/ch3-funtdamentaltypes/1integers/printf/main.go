package main

import (
	"flag"
	"fmt"
)

var (
	ox = flag.Bool("ox", false, "printf for octo and hex")
	r  = flag.Bool("r", false, "printf for runes")
)

func main() {
	flag.Parse()
	switch {
	case *ox:
		{

			printfOX()
		}
	case *r:
		{
			printfrune()
		}
	default:
		{
			fmt.Println("No method selectd")
		}
	}
}
