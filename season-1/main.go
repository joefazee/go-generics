package main

import "fmt"

type Order struct {
	Table  int
	Dishes []string
}

func First[T any](xs []T) (T, bool) {
	if len(xs) == 0 {
		var zero T
		return zero, false
	}
	return xs[0], true
}

func main() {
	orders := []Order{
		{Table: 4, Dishes: []string{"soup"}},
		{Table: 7, Dishes: []string{"pasta", "tiramisu"}},
	}

	first, ok := First(orders)
	fmt.Printf("%+v %v\n", first, ok)

	none, ok := First([]Order{})
	fmt.Printf("%+v %v\n", none, ok)

	dish, ok := First([]string{})
	fmt.Printf("%q %v\n", dish, ok)
}
