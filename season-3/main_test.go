package main

import (
	"context"
	"slices"
	"testing"
)

func TestSetKeepsEachValueOnce(t *testing.T) {
	seated := Set[int]{}
	seated.Add(4)
	seated.Add(7)
	seated.Add(4)
	if !seated.Has(4) || seated.Has(9) || len(seated) != 2 {
		t.Fatalf("seated = %v", seated)
	}
}

// len, append, index and range work, because a List is a slice underneath.
func TestListIsStillASlice(t *testing.T) {
	specials := List[string]{"soup"}
	specials = append(specials, "pasta")
	n := 0
	for range specials {
		n++
	}
	if len(specials) != 2 || specials[1] != "pasta" || n != 2 {
		t.Fatalf("specials = %v", specials)
	}
}

func TestHandlerIsAFunction(t *testing.T) {
	var got Order
	var notify Handler[Order] = func(ctx context.Context, o Order) error {
		got = o
		return nil
	}
	if err := notify(context.Background(), Order{Table: 4, Dish: "soup"}); err != nil || got.Table != 4 {
		t.Fatalf("got %v, %v", got, err)
	}
}

func TestPassCarriesOrders(t *testing.T) {
	pass := make(Pass[Order])
	go func() {
		pass <- Order{Table: 7, Dish: "pasta"}
		close(pass)
	}()
	var got []Order
	for o := range pass {
		got = append(got, o)
	}
	if len(got) != 1 || got[0].Table != 7 {
		t.Fatalf("got %v", got)
	}
}

func TestTreeWalksInOrder(t *testing.T) {
	var menu *Tree[string]
	for _, dish := range []string{"soup", "pasta", "risotto", "bread"} {
		menu = menu.Insert(dish)
	}
	var got []string
	menu.Walk(func(dish string) { got = append(got, dish) })
	if want := []string{"bread", "pasta", "risotto", "soup"}; !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}

	var prices *Tree[int]
	for _, p := range []int{1200, 450, 800, 450} {
		prices = prices.Insert(p)
	}
	var ps []int
	prices.Walk(func(p int) { ps = append(ps, p) })
	if want := []int{450, 450, 800, 1200}; !slices.Equal(ps, want) {
		t.Fatalf("got %v, want %v", ps, want)
	}
}
