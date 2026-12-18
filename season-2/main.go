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

// Impossible asks for a type that is int and string at once.
type Impossible interface {
	int
	string
}

func Never[T Impossible](x T) {}

// Show takes money as a plain parameter.
func Show(m Money) {}

// Printable is int64, or anything with a String method.
type Printable interface {
	~int64 | fmt.Stringer
}

// Key is int64, or anything comparable.
type Key interface {
	~int64 | comparable
}

func main() {
	prices := []Cents{1200, 450}
	fmt.Println(Receipt(prices))

	Never(4)
}
