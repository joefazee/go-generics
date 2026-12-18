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

func main() {
	var menu Store[string, Dish] = NewMemStore[string, Dish]()
	menu.Put("soup", Dish{Name: "soup", Price: 450})

	fmt.Println(menu.Get("soup"))
	fmt.Println(menu.Get("pizza"))
	fmt.Println(menu.Len())
}
