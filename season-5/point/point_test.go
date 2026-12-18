package point_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"kitchen/point"
)

func TestProvidePicksByName(t *testing.T) {
	printers := point.Provide[func(table int) string](point.NewSet(), "tickets.printers")
	printers.Add("kitchen", func(table int) string { return "kitchen ticket" })
	printers.Add("receipt", func(table int) string { return "receipt" })

	receipt, ok := printers.Pick("receipt")
	if !ok || receipt(4) != "receipt" {
		t.Fatalf("Pick(receipt) = %v", ok)
	}
	if _, ok := printers.Pick("bar"); ok {
		t.Fatal("found a bar printer nobody added")
	}
}

func TestSlotWantsExactlyOne(t *testing.T) {
	cash := func(total int) string { return "cash" }
	payment := point.Slot(point.NewSet(), "orders.payment", cash)

	pay, err := payment.Fold()
	if err != nil || pay(100) != "cash" {
		t.Fatalf("no providers: got %v, want the fallback", err)
	}

	payment.Add("card", func(total int) string { return "card" })
	pay, err = payment.Fold()
	if err != nil || pay(100) != "card" {
		t.Fatalf("one provider: got %v, want card", err)
	}

	payment.Add("wallet", func(total int) string { return "wallet" })
	if _, err := payment.Fold(); err == nil {
		t.Fatal("two providers: want an error")
	}
}

func TestObserveEveryoneHears(t *testing.T) {
	placed := point.Observe[func(context.Context, int) error](point.NewSet(), "orders.placed")
	var heard []string
	for _, who := range []string{"kitchen", "loyalty", "stock"} {
		placed.Add(who, func(ctx context.Context, table int) error {
			heard = append(heard, who)
			if who == "loyalty" {
				return errors.New("points service is down")
			}
			return nil
		})
	}

	hear, _ := placed.Fold()
	err := hear(context.Background(), 4)
	if len(heard) != 3 {
		t.Fatalf("heard by %v, want all three", heard)
	}
	if err == nil || err.Error() != "loyalty: points service is down" {
		t.Fatalf("err = %v, want the loyalty failure", err)
	}
}

func TestGuardFirstRefusalWins(t *testing.T) {
	checks := point.Guard[func(context.Context, int) error](point.NewSet(), "orders.check")
	var asked []string
	checks.Add("tables", func(ctx context.Context, table int) error {
		asked = append(asked, "tables")
		return errors.New("not seated")
	})
	checks.Add("kitchen", func(ctx context.Context, table int) error {
		asked = append(asked, "kitchen")
		return errors.New("closed")
	})

	check, _ := checks.Fold()
	err := check(context.Background(), 9)
	if err == nil || err.Error() != "tables refused: not seated" {
		t.Fatalf("err = %v, want the tables refusal", err)
	}
	if len(asked) != 1 {
		t.Fatalf("asked %v, want only tables", asked)
	}
}

func TestFilterFoldsLeft(t *testing.T) {
	happyHour := func(table int, total int) int { return total - 500 }
	service := func(table int, total int) int { return total + total/10 }

	prices := point.Filter[func(int, int) int](point.NewSet(), "orders.price")
	prices.Add("happy hour", happyHour)
	prices.Add("service", service)
	price, _ := prices.Fold()
	if got := price(4, 2150); got != 1815 {
		t.Fatalf("happy hour, then service: %d, want 1815", got)
	}

	swapped := point.Filter[func(int, int) int](point.NewSet(), "orders.price")
	swapped.Add("service", service)
	swapped.Add("happy hour", happyHour)
	price, _ = swapped.Fold()
	if got := price(4, 2150); got != 1865 {
		t.Fatalf("service, then happy hour: %d, want 1865", got)
	}
}

func TestAroundFirstIsOutermost(t *testing.T) {
	type take func(table int) error
	var trail []string
	layer := func(name string) func(take) take {
		return func(next take) take {
			return func(table int) error {
				trail = append(trail, name+" in")
				err := next(table)
				trail = append(trail, name+" out")
				return err
			}
		}
	}

	taking := point.Around[func(take) take](point.NewSet(), "orders.take")
	taking.Add("timing", layer("timing"))
	taking.Add("logging", layer("logging"))
	wrap, _ := taking.Fold()
	wrap(func(table int) error { trail = append(trail, "kitchen"); return nil })(4)

	want := "timing in, logging in, kitchen, logging out, timing out"
	if got := strings.Join(trail, ", "); got != want {
		t.Fatalf("got  %s\nwant %s", got, want)
	}
}
