package main

import (
	"context"
	"fmt"
)

// Set holds each value once.
type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T) {
	s[v] = struct{}{}
}

func (s Set[T]) Has(v T) bool {
	_, ok := s[v]
	return ok
}

// List is a slice of any element type.
type List[T any] []T

// Handler handles one value of type T.
type Handler[T any] func(context.Context, T) error

type Order struct {
	Table int
	Dish  string
}

// Pass carries values of one type between goroutines.
type Pass[T any] chan T

func main() {
	seated := Set[int]{}
	seated.Add(4)
	seated.Add(7)
	seated.Add(4)
	fmt.Println(seated.Has(4), seated.Has(9), len(seated))

	specials := List[string]{"soup"}
	specials = append(specials, "pasta")
	fmt.Println(specials, len(specials))

	var notify Handler[Order] = func(ctx context.Context, o Order) error {
		fmt.Println("kitchen: table", o.Table, "wants", o.Dish)
		return nil
	}
	notify(context.Background(), Order{Table: 4, Dish: "soup"})

	pass := make(Pass[Order])
	go func() {
		pass <- Order{Table: 7, Dish: "pasta"}
		close(pass)
	}()
	for o := range pass {
		fmt.Println("cooking", o.Dish, "for table", o.Table)
	}
}
