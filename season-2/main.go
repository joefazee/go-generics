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

// Money is any type built on int64 that knows how to print itself.
type Money interface {
	~int64
	String() string
}

// Receipt adds up the items and writes the total line.
func Receipt[T Money](items []T) string {
	total := Sum(items)
	return "Total: " + total.String()
}

func main() {
	prices := []Cents{1200, 450}
	fmt.Println(Receipt(prices))

	bills := []int64{1200, 450}
	fmt.Println(Receipt(bills))
}
