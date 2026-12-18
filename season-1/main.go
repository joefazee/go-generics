package main

import "fmt"

type Dish struct {
	Name  string
	Price float64
}

type Drink struct {
	Name  string
	Price float64
}

func Kind[T any](item T) string {
	switch any(item).(type) {
	case Dish:
		return "dish"
	case Drink:
		return "drink"
	}
	return "something else"
}

func main() {
	fmt.Println(Kind(Dish{Name: "Tiramisu"}))
	fmt.Println(Kind(Drink{Name: "Espresso"}))
	fmt.Println(Kind(42))
}
