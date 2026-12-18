package main

import (
	"cmp"
	"fmt"
)

// Cents is money, counted in cents.
type Cents int64

// Integer is any type built on a signed integer.
type Integer interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64
}

// Float is any type built on a float.
type Float interface {
	~float32 | ~float64
}

// Number is any type built on an integer or a float.
type Number interface {
	Integer | Float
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
func Largest[T cmp.Ordered](xs []T) T {
	best := xs[0]
	for _, x := range xs {
		if x > best {
			best = x
		}
	}
	return best
}

// Leftover is what remains when n is shared out evenly between k.
func Leftover[T Integer](n, k T) T {
	return n % k
}

func main() {
	prices := []Cents{1200, 450, 800}
	fmt.Println(Sum(prices), Largest(prices))

	plates := []int{3, 5, 2}
	fmt.Println(Sum(plates), Largest(plates))

	fmt.Println(Leftover(10, 3))

	dishes := []string{"jollof", "suya", "egusi"}
	fmt.Println(Largest(dishes))
}
