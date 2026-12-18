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

// Pop takes the newest value off the top.
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	top := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return top, true
}

// Len never uses the type parameter, so it can be blank.
func (s *Stack[_]) Len() int {
	return len(s.items)
}

// Sum adds up a stack of ints.
func (s *Stack[int]) Sum() int {
	total := 0
	for _, v := range s.items {
		total += v
	}
	return total
}

func main() {
	var pass Stack[Order]
	pass.Push(Order{Table: 4, Dish: "soup"})
	pass.Push(Order{Table: 7, Dish: "pasta"})

	next, ok := pass.Pop()
	fmt.Println(next, ok, pass.Len())

	tips := Stack[int]{}
	tips.Push(5)
	tips.Push(10)
	fmt.Println(tips.Sum())
}
