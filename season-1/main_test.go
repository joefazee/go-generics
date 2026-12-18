package main

import (
	"fmt"
	"slices"
	"testing"
)

func TestKeys(t *testing.T) {
	menu := map[string]Dish{"soup": {}, "pasta": {}}
	got := Keys(menu)
	slices.Sort(got)
	if !slices.Equal(got, []string{"pasta", "soup"}) {
		t.Errorf("Keys(menu) = %v", got)
	}
}

func TestMap(t *testing.T) {
	dishes := []Dish{{Name: "Tomato soup", Price: 6.5}, {Name: "Tiramisu", Price: 7.25}}
	names := Map(dishes, func(d Dish) string { return d.Name })
	if !slices.Equal(names, []string{"Tomato soup", "Tiramisu"}) {
		t.Errorf("names = %q", names)
	}
	prices := Map(dishes, func(d Dish) float64 { return d.Price })
	if fmt.Sprintf("%T", prices) != "[]float64" {
		t.Errorf("Map gave %T", prices)
	}
}

func TestDecode(t *testing.T) {
	order, err := Decode[Order]([]byte(`{"table": 4, "dishes": ["soup", "pasta"]}`))
	if err != nil || order.Table != 4 || !slices.Equal(order.Dishes, []string{"soup", "pasta"}) {
		t.Errorf("Decode[Order] = %+v, %v", order, err)
	}
	if _, err := Decode[Order]([]byte(`not json`)); err == nil {
		t.Error("Decode of bad JSON returned no error")
	}
}

func TestCast(t *testing.T) {
	settings := map[string]any{"tables": 12, "name": "Luigi's"}
	if n, ok := Cast[int](settings["tables"]); !ok || n != 12 {
		t.Errorf("Cast[int](tables) = %d, %v", n, ok)
	}
	if n, ok := Cast[int](settings["name"]); ok || n != 0 {
		t.Errorf("Cast[int](name) = %d, %v", n, ok)
	}
}
