package main

import "fmt"

// Set holds each value once.
type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s Set[T]) Has(v T) bool {
	_, ok := s[v]
	return ok
}

func main() {
	seated := Set[int]{}
	seated.Add(4)
	seated.Add(7)
	seated.Add(4)
	fmt.Println(seated.Has(4), seated.Has(9), len(seated))
}
