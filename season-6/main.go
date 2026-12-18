package main

import "fmt"

// Cents is money, counted in cents.
type Cents int64

// 1. Label says what kind of value is on a ticket.
func Label(v any) string {
	switch v.(type) {
	case Cents:
		return "a price"
	case string:
		return "a dish name"
	}
	return "something else"
}

// 2. A Dish and a Drink both have a Name.
type Dish struct {
	Name  string
	Price Cents
}

type Drink struct {
	Name  string
	Price Cents
}

func (d Dish) Title() string  { return d.Name }
func (d Drink) Title() string { return d.Name }

type Item interface{ Title() string }

func NameOf(item Item) string { return item.Title() }

// 3. Amount is any number built on int64 or float64.
type Amount interface{ ~int64 | ~float64 }

func Biggest[T Amount](xs []T) T {
	best := xs[0]
	for _, x := range xs {
		if x > best {
			best = x
		}
	}
	return best
}

// 4. WithTip adds a 15 percent tip.
func WithTip[T Amount](bill T) T {
	percent := T(15)
	return bill + bill*percent/100
}

// 5. Pair holds a key and a value.
type Pair[K, V any] struct {
	Key K
	Val V
}

var special = Pair[string, Cents]{"soup", 450}

// 6. Stack is a pile of anything.
type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func SumStack[T Amount](s *Stack[T]) T {
	var total T
	for _, v := range s.items {
		total += v
	}
	return total
}

// 7. A Kitchen prepares orders.
type Kitchen[T any] interface {
	Prepare(order T) T
}

// 8. A Printer prints any value.
type Printer interface{ Print(v any) string }

type Receipt struct{}

func (Receipt) Print(v any) string { return fmt.Sprint("receipt: ", v) }

var _ Printer = Receipt{}

// 9. Zip pairs up two lists.
func Zip[A, B any](as []A, bs []B) []Pair[A, B] {
	var out []Pair[A, B]
	for i := range min(len(as), len(bs)) {
		out = append(out, Pair[A, B]{as[i], bs[i]})
	}
	return out
}

// 10. Double doubles any amount.
func Double[T Amount](v T) T { return v * 2 }

// ID names a row, and remembers what kind of row it is.
type ID[_ any] string

func main() {
	fmt.Println(Label(Cents(450)), "/", Label("soup"))
	fmt.Println(NameOf(Dish{Name: "Jollof", Price: 1200}))
	fmt.Println(Biggest([]Cents{450, 1200, 800}))
	fmt.Println(WithTip(Cents(1000)), WithTip(10.0))
	fmt.Println(special.Key, special.Val)
	fmt.Println(Receipt{}.Print(special))
	fmt.Println(Double(Cents(450)))

	var id ID[Dish] = "dish-7"
	fmt.Printf("%T %v\n", id, id)
}
