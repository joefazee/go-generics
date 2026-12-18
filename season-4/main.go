package main

import (
	"cmp"
	"fmt"
)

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
}
