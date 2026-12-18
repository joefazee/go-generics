package main

import "fmt"

// Cents is money, counted in cents.
type Cents int64

// Number is any type built on an integer or a float.
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~float32 | ~float64
}

// Sum adds up every value in xs.
func Sum[T Number](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// Largest returns the biggest value in xs.
func Largest[T Number](xs []T) T {
	best := xs[0]
	for _, x := range xs {
		if x > best {
			best = x
		}
	}
	return best
}

// Leftover is what remains when n is shared out evenly between k.
func Leftover[T Number](n, k T) T {
	return n % k
}

func main() {
	prices := []Cents{1200, 450, 800}
	fmt.Println(Sum(prices), Largest(prices))

	plates := []int{3, 5, 2}
	fmt.Println(Sum(plates), Largest(plates))

	fmt.Println(Leftover(10, 3))
}
