package main

type Cents int64

type Dish struct {
	Name  string
	Price Cents
}

// Store keeps values of type V under keys of type K.
type Store[K comparable, V any] interface {
	Get(K) (V, bool)
	Put(K, V)
}

func main() {
}
