package main

import "fmt"

func Sum[T int | float64](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	counts := []int{3, 1, 4}
	fmt.Println("dishes sold:", Sum(counts))

	prices := []float64{12.5, 9.75, 4.25}
	fmt.Println("revenue:", Sum(prices))
}
