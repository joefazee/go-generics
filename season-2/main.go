package main

import "fmt"

// Sum adds up every value in xs.
func Sum[T any](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	plates := []int{3, 5, 2}
	fmt.Println(Sum(plates))
}
