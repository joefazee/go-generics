package main

import "fmt"

// Sum adds up every value in xs.
func Sum[T int64 | float64](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	bills := []int64{1200, 450}
	fmt.Println(Sum(bills))
}
