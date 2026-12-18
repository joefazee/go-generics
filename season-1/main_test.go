package main

import "testing"

func TestKind(t *testing.T) {
	cases := []struct {
		got, want string
	}{
		{Kind(Dish{Name: "Tiramisu"}), "dish"},
		{Kind(Drink{Name: "Espresso"}), "drink"},
		{Kind(42), "something else"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("Kind = %q, want %q", c.got, c.want)
		}
	}
}

// Everything Shelve does with a T is allowed for every T.
func TestShelve(t *testing.T) {
	if got := Shelve(Drink{Name: "Espresso", Price: 2.5}); got.Name != "Espresso" {
		t.Errorf("Shelve(drink) = %+v", got)
	}
	if got := Shelve(7); got != 7 {
		t.Errorf("Shelve(7) = %d", got)
	}
	if got := Shelve([]string{"soup"}); len(got) != 1 {
		t.Errorf("Shelve(slice) = %v", got)
	}
}
