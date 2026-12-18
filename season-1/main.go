package main

type Dish struct {
	Name  string
	Price float64
}

type Drink struct {
	Name  string
	Price float64
}

func Add[T any](a, b T) T {
	return a + b
}

func NameOf[T Dish | Drink](item T) string {
	return item.Name
}

func Kind[T any](item T) string {
	switch item.(type) {
	case Dish:
		return "dish"
	}
	return "drink"
}

func main() {
}
