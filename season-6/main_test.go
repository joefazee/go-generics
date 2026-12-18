package main

import "testing"

// The four versions the benchmarks compare must agree on the answer.
func TestAllVersionsAgree(t *testing.T) {
	dishes, pointers, priced := menu(1000)
	want := TotalDishes(dishes)
	if got := TotalPriced(priced); got != want {
		t.Errorf("TotalPriced = %v, want %v", got, want)
	}
	if got := Total(dishes); got != want {
		t.Errorf("Total(dishes) = %v, want %v", got, want)
	}
	if got := Total(pointers); got != want {
		t.Errorf("Total(pointers) = %v, want %v", got, want)
	}
	drinks := []*Drink{{"Zobo", 400}, {"Chapman", 900}}
	if got := Total(drinks); got != 1300 {
		t.Errorf("Total(drinks) = %v", got)
	}
}
