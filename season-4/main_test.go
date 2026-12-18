package main

import (
	"iter"
	"reflect"
	"slices"
	"testing"
)

var menu = []Dish{{"Tomato soup", 650}, {"Fish pie", 1450}, {"Crab pie", 1850}, {"Lemon tart", 700}}

func expensive(d Dish) bool { return d.Price > 1000 }

func TestWhereKeepsOnlyWhatKeepSaysYesTo(t *testing.T) {
	got := slices.Collect(Where(Dishes(menu), expensive))
	want := []Dish{{"Fish pie", 1450}, {"Crab pie", 1850}}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestWhereIsASeqOfTheSameV(t *testing.T) {
	// Under go test the main package's path is "kitchen", so %T says iter.Seq[kitchen.Dish];
	// under go run it says iter.Seq[main.Dish]. Compare the types, not the strings.
	if got, want := reflect.TypeOf(Where(Dishes(menu), expensive)), reflect.TypeFor[iter.Seq[Dish]](); got != want {
		t.Fatalf("Where returned %v, want %v", got, want)
	}
}

func TestWhereIsLazyAndStopsOnBreak(t *testing.T) {
	looked := 0
	counting := func(yield func(Dish) bool) {
		for _, d := range menu {
			looked++
			if !yield(d) {
				return
			}
		}
	}
	for range Where(iter.Seq[Dish](counting), expensive) {
		break
	}
	if looked != 2 {
		t.Fatalf("looked at %d dishes, want 2 (soup, then the fish pie we stopped at)", looked)
	}
}

func TestWhereWorksForAnyV(t *testing.T) {
	odd := slices.Collect(Where(slices.Values([]int{1, 2, 3, 4, 5}), func(n int) bool { return n%2 == 1 }))
	if !slices.Equal(odd, []int{1, 3, 5}) {
		t.Fatalf("odd = %v", odd)
	}
}
