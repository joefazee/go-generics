package main

import (
	"encoding/json"
	"fmt"
	"slices"
)

type Dish struct {
	Name  string
	Price float64
}

type Order struct {
	Table  int
	Dishes []string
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

func Decode[T any](data []byte) (T, error) {
	var v T
	err := json.Unmarshal(data, &v)
	return v, err
}

func Cast[To, From any](v From) (To, bool) {
	t, ok := any(v).(To)
	return t, ok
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

	data := []byte(`{"table": 4, "dishes": ["soup", "pasta"]}`)
	order, err := Decode[Order](data)
	fmt.Println(order, err)

	settings := map[string]any{"tables": 12, "name": "Luigi's"}
	tables, ok := Cast[int](settings["tables"])
	fmt.Println(tables, ok)

	bad, ok := Cast[int](settings["name"])
	fmt.Println(bad, ok)
}
