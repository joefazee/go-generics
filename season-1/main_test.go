package main

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestContains(t *testing.T) {
	if !Contains([]string{"soup", "pasta"}, "pasta") {
		t.Error("pasta not found")
	}
	if Contains([]int{2, 5, 9}, 4) {
		t.Error("4 found")
	}
	seated := []Table{{Number: 4, Seats: 2}, {Number: 7, Seats: 6}}
	if !Contains(seated, Table{Number: 7, Seats: 6}) {
		t.Error("table 7 not found")
	}
	// Ours agrees with the standard library.
	if Contains(seated, Table{Number: 7}) != slices.Contains(seated, Table{Number: 7}) {
		t.Error("Contains disagrees with slices.Contains")
	}
}

// any satisfies comparable (Go 1.20 and later), and comparing two
// slices hidden inside interfaces panics at run time.
func TestComparingSlicesInsideAnyPanics(t *testing.T) {
	specials := []any{"soup", []string{"soup", "bread"}}
	if !Contains(specials, "soup") {
		t.Error("soup not found")
	}
	defer func() {
		r := recover()
		err, ok := r.(error)
		if !ok || !strings.Contains(err.Error(), "comparing uncomparable type []string") {
			t.Errorf("recovered %v, want a comparing uncomparable panic", r)
		}
	}()
	Contains(specials, any([]string{"soup", "bread"}))
	t.Error("no panic")
}

func TestTally(t *testing.T) {
	got := Tally([]string{"soup", "pasta", "soup", "tiramisu", "soup"})
	want := map[string]int{"soup": 3, "pasta": 1, "tiramisu": 1}
	if !maps.Equal(got, want) {
		t.Errorf("Tally = %v", got)
	}
}
