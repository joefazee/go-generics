package main

import "fmt"

type Order struct {
	Table  int
	Dishes []string
}

func First[T any](xs []T) (v T, ok bool) {
	if len(xs) == 0 {
		return
	}
	return xs[0], true
}

func Find[T any](xs []T, match func(T) bool) (T, bool) {
	for _, x := range xs {
		if match(x) {
			return x, true
		}
	}
	var zero T
	return zero, false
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

	seven, ok := Find(orders, func(o Order) bool { return o.Table == 7 })
	fmt.Printf("%+v %v\n", seven, ok)

	nine, ok := Find(orders, func(o Order) bool { return o.Table == 9 })
	fmt.Printf("%+v %v\n", nine, ok)
}
