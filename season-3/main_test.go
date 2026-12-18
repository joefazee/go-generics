package main

import "testing"

func TestPushPopIsLastInFirstOut(t *testing.T) {
	var pass Stack[Order]
	pass.Push(Order{Table: 4, Dish: "soup"})
	pass.Push(Order{Table: 7, Dish: "pasta"})

	if got, ok := pass.Pop(); !ok || got.Table != 7 {
		t.Fatalf("first Pop = %v, %v; want table 7", got, ok)
	}
	if got, ok := pass.Pop(); !ok || got.Table != 4 {
		t.Fatalf("second Pop = %v, %v; want table 4", got, ok)
	}
	if pass.Len() != 0 {
		t.Fatalf("Len = %d, want 0", pass.Len())
	}
}

// Pop on an empty stack returns the zero value of T and false.
func TestPopEmptyReturnsZero(t *testing.T) {
	var pass Stack[Order]
	got, ok := pass.Pop()
	if ok || got != (Order{}) {
		t.Fatalf("Pop on empty = %v, %v", got, ok)
	}
}

type Cents int64

// SumStack works for any type in Number, including types built on int64.
func TestSumStack(t *testing.T) {
	tips := Stack[int]{}
	tips.Push(5)
	tips.Push(10)
	if got := SumStack(&tips); got != 15 {
		t.Fatalf("SumStack(int) = %d", got)
	}

	var prices Stack[Cents]
	prices.Push(450)
	prices.Push(1200)
	if got := SumStack(&prices); got != Cents(1650) {
		t.Fatalf("SumStack(Cents) = %d", got)
	}
}
