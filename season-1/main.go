package main

import "fmt"

type Order struct {
	Table  int
	Dishes []string
}

func Last[Elem any](xs []Elem) Elem {
	return xs[len(xs)-1]
}

func main() {
	dishes := []string{"soup", "pasta", "tiramisu"}
	orders := []Order{
		{Table: 4, Dishes: []string{"soup"}},
		{Table: 7, Dishes: []string{"pasta", "tiramisu"}},
	}

	fmt.Printf("%v %T\n", Last(dishes), Last(dishes))
	fmt.Printf("%v %T\n", Last(orders), Last(orders))
	fmt.Println(Last[string](dishes))

	lastOrder := Last[Order]
	fmt.Printf("%v %T\n", lastOrder(orders), lastOrder)
}
