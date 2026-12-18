package main

import "fmt"

// Sum adds up every value in xs.
func Sum[T int | float64](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// Average divides the sum by how many values there are.
func Average[T int | float64](xs []T) T {
	return Sum(xs) / T(len(xs))
}

// ServiceCharge is ten percent of the bill.
func ServiceCharge[T int | float64](bill T) T {
	return bill * 10 / 100
}

func main() {
	plates := []int{3, 5, 2}
	fmt.Println(Sum(plates))

	tips := []float64{2.5, 4.25}
	fmt.Println(Sum(tips))

	fmt.Println(Average(plates), Average(tips))

	fmt.Println(ServiceCharge(2550), ServiceCharge(25.5))
}
