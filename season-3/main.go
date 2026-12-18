package main

type Cents int64

type Dish struct {
	Name  string
	Price Cents
}

// List is a slice with methods.
type List[E any] []E

// MapList is the old way: a function for the whole package.
func MapList[E, R any](l List[E], f func(E) R) List[R] {
	out := make(List[R], 0, len(l))
	for _, v := range l {
		out = append(out, f(v))
	}
	return out
}

func main() {
}
