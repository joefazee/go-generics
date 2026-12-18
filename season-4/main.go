package main

import (
	"cmp"
	"fmt"
)

type Cents int64

// Max returns the larger of a and b.
func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func main() {
	guests := Max(3, 7)
	fmt.Printf("%v %T\n", guests, guests)

	rating := Max(4, 4.5)
	fmt.Printf("%v %T\n", rating, rating)

	bill := Max(Cents(450), 900)
	fmt.Printf("%v %T\n", bill, bill)

	fmt.Println(Max(Cents(450), 2.5))
}
