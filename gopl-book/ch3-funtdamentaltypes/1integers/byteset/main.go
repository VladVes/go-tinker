// 217 GoPL
// Как с помощью битовых операций можно испльзовать байт для представления небольшого множества?
// Как представить множества x {1;5} и y {1;2} как найти их пересечение, объединение, симметирческую разность и разность?
// Как будет выглядеть множество {0;4}? Как определить какие из чисел от 0 до 7 входят во множестов x {1;5}?
// Как для наглядности вывести байт в бинарном представлении с помощью fmt?
package main

import "fmt"

var (
	x = 1<<1 | 1<<5 // {1;5}
	y = 1<<1 | 1<<2 // {1;2}
)

func main() {
	fmt.Printf("Sets: x{1;5} = %08b\t y{1;2} = %08b\n", x, y)
	fmt.Printf("Intersection: %08b\n", x&y)
	fmt.Printf("Uniou: %08b\n", x|y)
	fmt.Printf("Sim diff: %08b\n", x^y)
	fmt.Printf("Diff x - y: %08b\n", x&^y)
	fmt.Printf("Set {0;4}: %08b\n", 1|1<<4)

	for i := 0; i < 7; i++ {
		fmt.Printf("check whether i is included in the set x, i == %d\n", i)
		if x&(1<<i) != 0 {
			fmt.Printf("x %08b contains i: %d\n", x, i)
		}
	}
}
