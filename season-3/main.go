package main

import "fmt"

type Order struct {
	Table int
	Dish  string
}

type Plate string

// Stack holds values of one type, T.
type Stack[T any] struct {
	items []T
}

func Push[T any](s *Stack[T], v T) {
	s.items = append(s.items, v)
}

// StackOf builds a stack from its items.
func StackOf[T any](items ...T) *Stack[T] {
	return &Stack[T]{items: items}
}

func main() {
	var pass Stack[Order]
	Push(&pass, Order{Table: 4, Dish: "soup"})
	Push(&pass, Order{Table: 7, Dish: "pasta"})
	fmt.Println(pass.items)

	var plates Stack[Plate]
	Push(&plates, "large")
	Push(&plates, "small")
	fmt.Println(plates.items)

	fmt.Printf("%T\n%T\n", pass, plates)

	specials := StackOf(Order{Table: 2, Dish: "salad"})
	tips := StackOf(5, 10, 20)
	fmt.Printf("%T\n%T\n", specials, tips)
}
