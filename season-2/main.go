package main

import "fmt"

// Cents is money, counted in cents.
type Cents int64

// Grams is how much food goes on a plate.
type Grams float64

// Sum adds up every value in xs.
func Sum[T ~int64 | ~float64](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// Double is twice the price.
func Double[T ~Cents](price T) T {
	return price * 2
}

func main() {
	bills := []int64{1200, 450}
	fmt.Println(Sum(bills))

	prices := []Cents{1200, 450}
	total := Sum(prices)
	fmt.Printf("%v %T\n", total, total)

	portions := []Grams{250, 180.5}
	weight := Sum(portions)
	fmt.Printf("%v %T\n", weight, weight)

	fmt.Println(Double(prices[1]))
}
