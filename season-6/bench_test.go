package main

import "testing"

// sink keeps the compiler from throwing the results away.
var sink Cents

// menu builds the same n dishes three ways: values, pointers, and interfaces.
func menu(n int) ([]Dish, []*Dish, []Priced) {
	dishes := make([]Dish, n)
	pointers := make([]*Dish, n)
	priced := make([]Priced, n)
	for i := range dishes {
		dishes[i] = Dish{"dish", Cents(i % 3000)}
		pointers[i] = &dishes[i]
		priced[i] = dishes[i]
	}
	return dishes, pointers, priced
}

func BenchmarkConcrete(b *testing.B) {
	dishes, _, _ := menu(1000)
	for b.Loop() {
		sink = TotalDishes(dishes)
	}
}

func BenchmarkInterface(b *testing.B) {
	_, _, priced := menu(1000)
	for b.Loop() {
		sink = TotalPriced(priced)
	}
}

func BenchmarkGeneric(b *testing.B) {
	dishes, _, _ := menu(1000)
	for b.Loop() {
		sink = Total(dishes)
	}
}

func BenchmarkGenericPointers(b *testing.B) {
	_, pointers, _ := menu(1000)
	for b.Loop() {
		sink = Total(pointers)
	}
}
