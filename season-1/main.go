package main

import (
	"fmt"
	"slices"
)

type Dish struct {
	Name  string
	Price float64
}

func Keys[K comparable, V any](m map[K]V) []K {
	keys := make([]K, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func main() {
	menu := map[string]Dish{
		"soup":     {Name: "Tomato soup", Price: 6.5},
		"pasta":    {Name: "Pasta al pomodoro", Price: 12},
		"tiramisu": {Name: "Tiramisu", Price: 7.25},
	}

	codes := Keys(menu)
	slices.Sort(codes)
	fmt.Println(codes)

	dishes := []Dish{menu["soup"], menu["pasta"]}
	names := Map(dishes, func(d Dish) string { return d.Name })
	fmt.Printf("%q\n", names)
}
