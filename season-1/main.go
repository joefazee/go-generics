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

func Shelve[T any](item T) T {
	copied := item
	row := []T{item, copied}
	byName := map[string]T{"today": item}
	pass := make(chan T, 1)
	pass <- item
	ptr := &item
	var boxed any = item
	fmt.Println(len(row), len(byName), boxed)
	<-pass
	return *ptr
}

func main() {
	fmt.Println(Kind(Dish{Name: "Tiramisu"}))
	fmt.Println(Kind(Drink{Name: "Espresso"}))
	fmt.Println(Kind(42))

	fmt.Println(Shelve(Drink{Name: "Espresso", Price: 2.5}))
}
