package main

import "fmt"

type Order struct {
	Table int
	Dish  string
}

// Pager sends a short message to the staff.
type Pager struct{}

// Notify pages about a value of any type.
func (Pager) Notify[T any](v T) error {
	fmt.Println("page:", v)
	return nil
}

func main() {
	var p Pager
	p.Notify(Order{Table: 4, Dish: "soup"})
	p.Notify("kitchen closes at ten")
}
