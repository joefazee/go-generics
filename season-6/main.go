// Every piece of Go generics syntax, in order, in one file you can keep.
// A "// no:" line does not compile, and the "// error:" line under it is
// what Go 1.27 says. syntax_test.go compiles every one of them to prove it.
package main

import (
	"cmp"
	"context"
	"fmt"
	"iter"
	"slices"
	"strconv"
	"strings"
)

type Cents int64

func (c Cents) String() string { return fmt.Sprintf("$%d.%02d", c/100, c%100) }

type Dish struct {
	Name string
	Base Cents
}

type Drink struct {
	Name string
	Base Cents
}

type Order struct{ Table int }

// 1. A type parameter list: T is the type parameter, any is its constraint.
func Last[T any](xs []T) T { return xs[len(xs)-1] }

// 2. A type argument, written by hand. A generic function used as a value
// must be instantiated first.
var lastName = Last[string]

// no: var f = Last
// error: cannot use generic function Last without instantiation

// 3. Several type parameters, grouped when they share a constraint.
func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

// 4. Order matters: the caller writes To, and Go infers From.
func Cast[To, From any](v From) (To, bool) {
	to, ok := any(v).(To)
	return to, ok
}

// 5. comparable allows == and map keys.
func Contains[T comparable](xs []T, x T) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}

// no: var _ = Contains([][]int{{1}}, []int{1})
// error: []int does not satisfy comparable

// 6. The zero value of T: a named result, var zero T, or *new(T).
func First[T any](xs []T) (v T, ok bool) {
	if len(xs) == 0 {
		return
	}
	return xs[0], true
}

func Zero[T any]() T { return *new(T) }

// 7. In the body, a T only allows what its constraint allows.
func Describe[T any](v T) string {
	switch any(v).(type) {
	case string:
		return "a string"
	}
	return "something else"
}

// no: func Double[T any](v T) T { return v + v }
// error: operator + not defined on v
// no: func Kind[T any](v T) { switch v.(type) {} }
// error: cannot use type switch on type parameter value v
// no: func NameOf[T Dish | Drink](v T) string { return v.Name }
// error: v.Name undefined (type T has no field or method Name)

// 8. A constraint is an interface, and it can ask for methods.
type Priced interface{ Price() Cents }

func (d Dish) Price() Cents { return d.Base }

func Total[T Priced](items []T) Cents {
	var sum Cents
	for _, it := range items {
		sum += it.Price()
	}
	return sum
}

func TotalAll(items []Priced) Cents { return Total(items) }

// no: var _ = TotalAll([]Dish{})
// error: cannot use []Dish{} (value of type []Dish) as []Priced value

// 9. A union: an operator works when every type in the set has it.
// Conversions and untyped constants work too.
func Sum[T int | float64](xs []T) T {
	var total T = 0
	for _, x := range xs {
		total += x
	}
	return total
}

func Average[T int | float64](xs []T) T { return Sum(xs) / T(len(xs)) }

// 10. The tilde: every type whose underlying type is int64.
type Money interface{ ~int64 }

// no: type Bad interface{ ~Cents }
// error: invalid use of ~ (underlying type of Cents is int64)

// 11. Named and embedded constraints, and cmp.Ordered.
// [T ~int] is short for [T interface{ ~int }].
type Number interface{ ~int | ~int64 | ~float64 }

type Sortable interface{ Number | ~string }

func Max[T cmp.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

func Twice[T ~int](v T) T { return v * 2 }

// 12. A type and a method together, and the edges of a constraint.
type Printable interface {
	~int64
	String() string
}

func Show[T Printable](v T) string { return v.String() }

type Impossible interface {
	int
	string
}

func Never[T Impossible]() {}

// no: var _ = Never[int]
// error: cannot satisfy Impossible (empty type set)
// no: var n Number
// error: cannot use type Number outside a type constraint
// no: type Shown interface{ int | fmt.Stringer }
// error: cannot use fmt.Stringer in union (fmt.Stringer contains methods)
// no: type Same interface{ int | comparable }
// error: cannot use comparable in union

// 13. A pointer method constraint: the caller writes T, and Go works out PT.
func (o *Order) Load(b []byte) error {
	n, err := strconv.Atoi(string(b))
	o.Table = n
	return err
}

func LoadAll[T any, PT interface {
	*T
	Load([]byte) error
}](rows [][]byte) ([]T, error) {
	out := make([]T, len(rows))
	for i, row := range rows {
		if err := PT(&out[i]).Load(row); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// 14. The parsing trap: [P *int] reads like an array length.
// A trailing comma, or interface{ *int }, fixes it.
type Ref[P *int,] struct{ p P }

type Ref2[P interface{ *int }] struct{ p P }

// no: type Broken[P *int] struct{ p P }
// error: int (type) is not an expression

// 15. A generic type. Types are never inferred, so write the type
// arguments, or add a constructor function, which is inferred.
type Stack[T any] struct{ items []T }

func StackOf[T any](vs ...T) *Stack[T] { return &Stack[T]{items: vs} }

// no: var _ = Stack{}
// error: cannot use generic type Stack[T any] without instantiation

// 16. Methods on a generic type. The receiver declares the names,
// so they can differ, or be _ when unused.
func (s *Stack[T]) Push(v T) { s.items = append(s.items, v) }

func (s *Stack[E]) Pop() (E, bool) {
	var zero E
	if len(s.items) == 0 {
		return zero, false
	}
	v := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return v, true
}

func (s *Stack[_]) Len() int { return len(s.items) }

// There is no specialization: [int] here declares a parameter named int.
// no: func (s *Stack[int]) Sum() int { n := 0; for _, v := range s.items { n += v }; return n }
// error: mismatched types int and int

// 17. Maps, slices, funcs and channels can be generic, and a type can refer to itself.
type Set[T comparable] map[T]struct{}

func (s Set[T]) Add(v T)      { s[v] = struct{}{} }
func (s Set[T]) Has(v T) bool { _, ok := s[v]; return ok }

type List[E any] []E

type Handler[T any] func(context.Context, T) error

type Result[T any] struct {
	Val T
	Err error
}

type Results[T any] chan Result[T]

type Tree[T cmp.Ordered] struct {
	Left, Right *Tree[T]
	Val         T
}

// no: type Wrapper[P any] P
// error: cannot use a type parameter as RHS in type declaration
// no: type Box[T any] struct{ T }
// error: embedded field type cannot be a (pointer to a) type parameter

// 18. A generic interface is an ordinary type, and a constraint.
type Store[K comparable, V any] interface {
	Get(K) (V, bool)
	Put(K, V)
}

type MemStore[K comparable, V any] struct{ m map[K]V }

func (s *MemStore[K, V]) Get(k K) (V, bool) { v, ok := s.m[k]; return v, ok }
func (s *MemStore[K, V]) Put(k K, v V)      { s.m[k] = v }

func Fill[S Store[string, Dish]](s S, ds ...Dish) {
	for _, d := range ds {
		s.Put(d.Name, d)
	}
}

// 19. A constraint that refers to itself.
type Adder[A Adder[A]] interface{ Add(A) A }

func (c Cents) Add(o Cents) Cents { return c + o }

func SumAll[A Adder[A]](xs []A) A {
	var total A
	for _, x := range xs {
		total = total.Add(x)
	}
	return total
}

// 20. A generic alias: the same type under another name, so no new methods.
type Named[V any] = iter.Seq2[string, V]

// no: func (n Named[V]) Count() int { return 0 }
// error: cannot define new methods on generic alias type Named[V any]

// 21. A generic method: a method with type parameters of its own.
func (l List[E]) Apply[R any](f func(E) R) List[R] {
	out := make(List[R], 0, len(l))
	for _, v := range l {
		out = append(out, f(v))
	}
	return out
}

// 22. An interface method cannot have type parameters,
// and a generic method satisfies no interface.
type Applier interface {
	Apply(func(string) string) List[string]
}

// no: type Mapper interface{ Apply[R any](func(string) R) List[R] }
// error: interface method must have no type parameters
// no: var _ Applier = List[string]{}
// error: List[string] does not implement Applier (wrong type for method Apply)

// 23. Inference: from the arguments, from untyped constants, or not at all.
var biggest = Max(1, 2.5)

// no: var z = Zero()
// error: cannot infer T

// 24. [S ~[]E, E any]: the caller's own slice type comes back,
// and len, index and range work on S.
func Filter[S ~[]E, E any](s S, keep func(E) bool) S {
	var out S
	for i := range len(s) {
		if keep(s[i]) {
			out = append(out, s[i])
		}
	}
	return out
}

// 25. The same for maps: [M ~map[K]V, K comparable, V any].
func Merge[M ~map[K]V, K comparable, V any](dst, src M) M {
	for k, v := range src {
		dst[k] = v
	}
	return dst
}

// 26. A function-shaped constraint that names another type parameter.
type OrderPlaced func(context.Context, Order) error

func Safely[F ~func(context.Context, E) error, E any](f F) F {
	return func(ctx context.Context, e E) (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("recovered: %v", r)
			}
		}()
		return f(ctx, e)
	}
}

// 27. A generic function as a value: inferred from where it goes.
// A function literal cannot have type parameters.
var describeDish func(Dish) string = Describe

// no: var g = func[T any](v T) T { return v }
// error: function type must have no type parameters

// 28. A type parameter that is never stored: a phantom type, and a typed key.
type ID[T any] string

type Key[T any] struct{ name string }

type Settings map[string]any

func Get[T any](s Settings, k Key[T]) (T, bool) {
	v, ok := s[k.name].(T)
	return v, ok
}

// 29. Many types in one slice: hide the type behind an interface,
// and get it back with a type assertion in one generic function.
type Declared interface{ declaredName() string }

type Point[F any] struct {
	name string
	fns  []F
}

func (p *Point[F]) declaredName() string { return p.name }

func Find[F any](all []Declared, name string) (*Point[F], bool) {
	for _, d := range all {
		if p, ok := d.(*Point[F]); ok && p.name == name {
			return p, true
		}
	}
	return nil, false
}

// 30. Iterators are generic function types: iter.Seq[V] and iter.Seq2[K, V].
func Where[V any](seq iter.Seq[V], keep func(V) bool) iter.Seq[V] {
	return func(yield func(V) bool) {
		for v := range seq {
			if keep(v) && !yield(v) {
				return
			}
		}
	}
}

// 31. Leftovers: a blank type parameter, and two things that do not exist.
type Tag[_ any] string

// no: func Zip[Ts ...any](lists Ts) {}
// error: invalid use of ...
// no: func Tip[T ~int64]() T { const rate T = 15; return rate }
// error: invalid constant type T

func main() {
	dishes := []Dish{{"Pepper soup", 1500}, {"Jollof rice", 1200}}

	fmt.Println("1-3:", Last(dishes).Name, lastName([]string{"soup", "rice"}),
		Map(dishes, func(d Dish) string { return d.Name }))
	s, ok := Cast[string](any("zobo"))
	fmt.Println("4:", s, ok)

	fmt.Println("5:", Contains([]any{"soup", 450}, any(450)))
	func() {
		defer func() { fmt.Println("5: recovered:", recover()) }()
		Contains([]any{[]int{1}}, any([]int{1}))
	}()

	_, found := First([]Order{})
	fmt.Println("6-9:", found, Zero[Cents](), Describe("soup"), Total(dishes),
		TotalAll([]Priced{dishes[0]}), Sum([]float64{1.5, 2}), Average([]int{3, 5}))

	orders, err := LoadAll[Order]([][]byte{[]byte("4"), []byte("7")})
	fmt.Println("11-13:", Max("rice", "soup"), Twice(21), Show(Cents(450)), orders, err)

	st := StackOf("soup", "rice")
	st.Push("zobo")
	top, _ := st.Pop()
	set := Set[string]{}
	set.Add("soup")
	var store Store[string, Dish] = &MemStore[string, Dish]{m: map[string]Dish{}}
	Fill(store, dishes...)
	_, inStore := store.Get("Jollof rice")
	fmt.Println("15-19:", top, st.Len(), set.Has("soup"), inStore, SumAll([]Cents{450, 1200}))

	names := List[string]{"soup", "rice"}
	upper := List[string].Apply[string]
	fmt.Println("21:", names.Apply(strings.ToUpper), names.Apply[int](func(s string) int { return len(s) }),
		upper(names, strings.ToUpper))

	type Orders []Order
	big := Filter(Orders{{4}, {12}}, func(o Order) bool { return o.Table > 10 })
	fmt.Printf("23-25: %T %T %v %v\n", biggest, big, big, Merge(map[string]int{"a": 1}, map[string]int{"b": 2}))

	var placed OrderPlaced = func(context.Context, Order) error { panic("oven on fire") }
	placed = Safely(placed)
	prices := []Cents{1500, 400}
	slices.SortFunc(prices, cmp.Compare)
	fmt.Printf("26-27: %T %v, %v %v\n", placed, placed(context.Background(), Order{4}), describeDish(dishes[0]), prices)

	var dishID ID[Dish] = "d-1"
	tip, _ := Get(Settings{"tip": Cents(250)}, Key[Cents]{"tip"})
	point, _ := Find[OrderPlaced]([]Declared{&Point[OrderPlaced]{name: "placed"}}, "placed")
	busy := Where(slices.Values([]int{4, 12, 7}), func(t int) bool { return t > 5 })
	var vip Tag[Order] = "vip"
	fmt.Println("28-31:", dishID, tip, point.name, slices.Collect(busy), vip)
}
