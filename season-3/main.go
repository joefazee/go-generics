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

// Handler handles values of one type, T.
type Handler[T any] interface {
	Handle(T) error
}

// Kitchen handles orders.
type Kitchen struct{}

func (Kitchen) Handle(o Order) error {
	fmt.Println("cooking", o.Dish, "for table", o.Table)
	return nil
}

func main() {
	var n Notifier = Pager{}
	Notify(n, Order{Table: 4, Dish: "soup"})
	Notify(n, "kitchen closes at ten")

	var h Handler[Order] = Kitchen{}
	h.Handle(Order{Table: 7, Dish: "pasta"})
}
