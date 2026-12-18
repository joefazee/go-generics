package main

import "fmt"

// Cents is money, counted in cents.
type Cents int64

func (c Cents) String() string {
	return fmt.Sprintf("$%d.%02d", c/100, c%100)
}

// Sum adds up every value in xs.
func Sum[T ~int64](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

func main() {
	prices := []Cents{1200, 450}
	fmt.Println(Sum(prices))
}
