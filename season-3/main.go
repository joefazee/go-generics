package main

import "fmt"

type Order struct {
	Table int
	Dish  string
}

// Notifier sends a message to someone.
type Notifier interface {
	Send(msg string) error
}

// Pager sends a short message to the staff.
type Pager struct{}

func (Pager) Send(msg string) error {
	fmt.Println("page:", msg)
	return nil
}

// Notify tells n about a value of any type.
func Notify[T any](n Notifier, v T) error {
	return n.Send(fmt.Sprint(v))
}

func main() {
	var n Notifier = Pager{}
	Notify(n, Order{Table: 4, Dish: "soup"})
	Notify(n, "kitchen closes at ten")
}
