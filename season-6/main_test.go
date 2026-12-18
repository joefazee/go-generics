package main

import (
	"errors"
	"math/rand/v2"
	"testing"
)

// The over-generic versions from e2-s0, kept here to prove the plain code does the same thing.

func mapOld[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

func filterOld[T any](xs []T, keep func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if keep(x) {
			out = append(out, x)
		}
	}
	return out
}

func reduceOld[T, A any](xs []T, start A, f func(A, T) A) A {
	acc := start
	for _, x := range xs {
		acc = f(acc, x)
	}
	return acc
}

func tableTotalOld(orders []Order, table int) Cents {
	return reduceOld(
		mapOld(
			filterOld(orders, func(o Order) bool { return o.Table == table }),
			func(o Order) Cents {
				return reduceOld(o.Dishes, Cents(0), func(sum Cents, d Dish) Cents { return sum + d.Base })
			},
		),
		Cents(0),
		func(sum, c Cents) Cents { return sum + c },
	)
}

func priceOfOld[T Dish | Drink | Combo](item T) Cents {
	switch v := any(item).(type) {
	case Dish:
		return v.Base
	case Drink:
		if v.Refill {
			return v.Base + 100
		}
		return v.Base
	case Combo:
		var total Cents
		for _, d := range v.Dishes {
			total += d.Base
		}
		return total - v.Discount
	}
	panic("unreachable")
}

func TestTableTotalMatchesTheChain(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for range 1000 {
		var orders []Order
		for range r.IntN(8) {
			o := Order{Table: r.IntN(5)}
			for range r.IntN(4) {
				o.Dishes = append(o.Dishes, Dish{Name: "d", Base: Cents(r.IntN(5000))})
			}
			orders = append(orders, o)
		}
		table := r.IntN(5)
		if got, want := TableTotal(orders, table), tableTotalOld(orders, table); got != want {
			t.Fatalf("TableTotal(%v, %d) = %v, chain says %v", orders, table, got, want)
		}
	}
}

func TestPriceMatchesPriceOf(t *testing.T) {
	soup := Dish{"Pepper soup", 1500}
	rice := Dish{"Jollof rice", 1200}
	for _, d := range []Drink{{"Zobo", 400, true}, {"Water", 200, false}} {
		if d.Price() != priceOfOld(d) {
			t.Errorf("%v: %v != %v", d, d.Price(), priceOfOld(d))
		}
	}
	c := Combo{[]Dish{soup, rice}, 300}
	if c.Price() != priceOfOld(c) || c.Price() != 2400 {
		t.Errorf("combo: %v", c.Price())
	}
	if soup.Price() != priceOfOld(soup) {
		t.Errorf("dish: %v", soup.Price())
	}
}

type recorder struct {
	tables []int
	err    error
}

func (r *recorder) Notify(table int, msg string) error {
	r.tables = append(r.tables, table)
	return r.err
}

func TestAnnounceTakesAnyNotifier(t *testing.T) {
	r := &recorder{}
	if err := Announce(r, Order{Table: 9}); err != nil || len(r.tables) != 1 || r.tables[0] != 9 {
		t.Fatalf("Announce: %v %v", err, r.tables)
	}
	boom := errors.New("pager offline")
	if err := Announce(&recorder{err: boom}, Order{}); !errors.Is(err, boom) {
		t.Fatalf("Announce error: %v", err)
	}
}
