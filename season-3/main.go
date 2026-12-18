package main

import "fmt"

type Order struct {
	Table int
	Dish  string
}

// Stack holds values of one type, T.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func main() {
	var pass Stack[Order]
	pass.Push(Order{Table: 4, Dish: "soup"})
	pass.Push(Order{Table: 7, Dish: "pasta"})
	fmt.Println(pass.items)
}
