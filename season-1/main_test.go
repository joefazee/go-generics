package main

import (
	"fmt"
	"testing"
)

func TestLast(t *testing.T) {
	dishes := []string{"soup", "pasta", "tiramisu"}
	if got := Last(dishes); got != "tiramisu" {
		t.Errorf("Last(dishes) = %q, want tiramisu", got)
	}
	// Writing the type argument by hand gives the same function.
	if got := Last[string](dishes); got != "tiramisu" {
		t.Errorf("Last[string](dishes) = %q, want tiramisu", got)
	}
	orders := []Order{{Table: 4}, {Table: 7}}
	if got := Last(orders); got.Table != 7 {
		t.Errorf("Last(orders).Table = %d, want 7", got.Table)
	}
	// An instantiated generic function is an ordinary function value.
	lastOrder := Last[Order]
	if got := fmt.Sprintf("%T", lastOrder); got != "func([]main.Order) main.Order" {
		t.Errorf("type of Last[Order] = %s", got)
	}
}

// Last on an empty slice panics: episode 5 fixes that with (T, bool).
func TestLastEmptyPanics(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("Last of an empty slice did not panic")
		}
	}()
	Last([]string{})
}
