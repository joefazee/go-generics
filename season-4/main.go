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

// Zero returns the zero value of T.
func Zero[T any]() T {
	var zero T
	return zero
}

func main() {
	guests := Max(3, 7)
	fmt.Printf("%v %T\n", guests, guests)

	rating := Max(4, 4.5)
	fmt.Printf("%v %T\n", rating, rating)

	bill := Max(Cents(450), 900)
	fmt.Printf("%v %T\n", bill, bill)

	tip := Zero[Cents]()
	fmt.Printf("%v %T\n", tip, tip)

	var reset func() Cents = Zero
	fmt.Printf("%v %T\n", reset(), reset)
}
