package main

import (
	"cmp"
	"fmt"
)

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Zero[T any]() T {
	var zero T
	return zero
}

func main() {
	fmt.Println(Max(3, 7))
	fmt.Println(Zero())
}
