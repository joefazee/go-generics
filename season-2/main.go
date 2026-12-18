package main

import "fmt"

// Sum adds up every value in xs.
func Sum[T int | float64 | string | bool](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	plates := []int{3, 5, 2}
	fmt.Println(Sum(plates))

	tips := []float64{2.5, 4.25}
	fmt.Println(Sum(tips))

	words := []string{"jollof ", "and ", "plantain"}
	fmt.Println(Sum(words))
}
