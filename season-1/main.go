package main

import "fmt"

func SumInts(xs []int) int {
	var total int
	for _, x := range xs {
		total += x
	}
	return total
}

func SumFloats(xs []float64) float64 {
	var total float64
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	counts := []int{3, 1, 4}
	fmt.Println("dishes sold:", SumInts(counts))

	prices := []float64{12.5, 9.75, 4.25}
	fmt.Println("revenue:", SumFloats(prices))
}
