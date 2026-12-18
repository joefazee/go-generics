package main

import "fmt"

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

// MemStore is a Store that lives in memory.
type MemStore[K comparable, V any] struct {
	items map[K]V
}

func NewMemStore[K comparable, V any]() *MemStore[K, V] {
	return &MemStore[K, V]{items: map[K]V{}}
}

func (m *MemStore[K, V]) Get(k K) (V, bool) {
	v, ok := m.items[k]
	return v, ok
}

func (m *MemStore[K, V]) Put(k K, v V) {
	m.items[k] = v
}

func (m *MemStore[K, V]) Len() int {
	return len(m.items)
}

// Preload fills any Store, and gives back the caller's own type.
func Preload[S Store[K, V], K comparable, V any](s S, items map[K]V) S {
	for k, v := range items {
		s.Put(k, v)
	}
	return s
}

// Adder is anything that can add another of its own type.
type Adder[A Adder[A]] interface {
	Add(A) A
}

func (c Cents) Add(d Cents) Cents {
	return c + d
}

// SumAll adds up values that know how to add themselves.
func SumAll[A Adder[A]](first A, rest ...A) A {
	total := first
	for _, v := range rest {
		total = total.Add(v)
	}
	return total
}

func main() {
	var menu Store[string, Dish] = NewMemStore[string, Dish]()
	menu.Put("soup", Dish{Name: "soup", Price: 450})

	fmt.Println(menu.Get("soup"))
	fmt.Println(menu.Get("pizza"))

	store := Preload(NewMemStore[string, Dish](), map[string]Dish{
		"pasta":   {Name: "pasta", Price: 1200},
		"risotto": {Name: "risotto", Price: 1400},
	})
	fmt.Println(store.Len())
	fmt.Printf("%T\n", store)

	fmt.Println(SumAll(Cents(450), 1200, 1400))
}
