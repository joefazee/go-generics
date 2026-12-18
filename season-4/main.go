package main

import "fmt"

type Cents int64

type Order struct{ Table int }

type Dish struct{ Name string }

// ID is a string that knows what it identifies.
type ID[T any] string

// CancelOrder cancels one order.
func CancelOrder(id ID[Order]) {
	fmt.Println("cancel order", id)
}

// Settings holds values of many types, by name.
type Settings map[string]any

// Key names a setting and says what type its value has.
type Key[T any] struct{ name string }

var (
	ServiceCharge = Key[Cents]{"service_charge"}
	KitchenOpen   = Key[bool]{"kitchen_open"}
)

// Put stores v under k.
func Put[T any](s Settings, k Key[T], v T) {
	s[k.name] = v
}

// Get returns the value under k, already typed.
func Get[T any](s Settings, k Key[T]) (T, bool) {
	v, ok := s[k.name].(T)
	return v, ok
}

func main() {
	orderID := ID[Order]("o-17")
	dishID := ID[Dish]("d-4")

	CancelOrder(orderID)
	fmt.Printf("%T %T\n", orderID, dishID)

	settings := Settings{}
	Put(settings, ServiceCharge, 250)
	Put(settings, KitchenOpen, true)
	Put(settings, KitchenOpen, "yes")

	charge, _ := Get(settings, ServiceCharge)
	open, _ := Get(settings, KitchenOpen)
	fmt.Printf("%v %T, %v %T\n", charge, charge, open, open)
}
