// Package point declares extension points: named places where other code plugs in.
package point

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"slices"
)

// Info is what anyone may know about a point without knowing its type.
type Info struct {
	Name, Kind, Doc string
}

// Point is a name and a callback type. F says which callbacks fit.
type Point[F any] struct {
	info Info
	in   *Set
	fold func(Named[F]) (F, error)
}

// Info describes the point.
func (p *Point[F]) Info() Info {
	return p.info
}

// Add plugs fn into the point. The compiler checks that fn is an F.
func (p *Point[F]) Add(who string, fn F) {
	p.in.added[p] = append(p.in.added[p], entry{who, fn})
}

// Named yields who added a callback, and the callback.
type Named[F any] = iter.Seq2[string, F]

// All yields every callback added to the point, in the order they were added.
func (p *Point[F]) All() Named[F] {
	return func(yield func(string, F) bool) {
		for _, e := range p.in.added[p] {
			if !yield(e.who, e.fn.(F)) {
				return
			}
		}
	}
}

// Pick finds the callback that who added.
func (p *Point[F]) Pick(who string) (F, bool) {
	for name, fn := range p.All() {
		if name == who {
			return fn, true
		}
	}
	var zero F
	return zero, false
}

// Fold turns every callback into the one function a call site uses.
func (p *Point[F]) Fold() (F, error) {
	if p.fold == nil {
		var zero F
		return zero, fmt.Errorf("%s: pick a %s point by name", p.info.Name, p.info.Kind)
	}
	return p.fold(p.All())
}

// Declared is a point with its type erased.
type Declared interface {
	Info() Info
}

// Set is every point we declare, and everything plugged into them.
type Set struct {
	points []Declared
	added  map[Declared][]entry
}

type entry struct {
	who string
	fn  any // always the F of its point: Add is the only writer
}

// NewSet makes an empty set.
func NewSet() *Set {
	return &Set{added: map[Declared][]entry{}}
}

// All yields every declared point, in the order they were declared.
func (s *Set) All() iter.Seq[Declared] {
	return slices.Values(s.points)
}

// Option adjusts a declaration.
type Option func(*Info)

// Doc describes a point for the people who plug into it.
func Doc(text string) Option {
	return func(i *Info) { i.Doc = text }
}

// declare is the one constructor behind every kind of point.
func declare[F any](in *Set, name, kind string, opts []Option) *Point[F] {
	p := &Point[F]{info: Info{Name: name, Kind: kind}, in: in}
	for _, opt := range opts {
		opt(&p.info)
	}
	in.points = append(in.points, p)
	return p
}

// Provide: named values that someone picks by name.
func Provide[T any](in *Set, name string, opts ...Option) *Point[T] {
	return declare[T](in, name, "provide", opts)
}

// Slot: exactly one provider answers, or the fallback when there is none.
func Slot[F any](in *Set, name string, fallback F, opts ...Option) *Point[F] {
	p := declare[F](in, name, "slot", opts)
	p.fold = func(all Named[F]) (F, error) {
		chosen := fallback
		var names []string
		for who, fn := range all {
			chosen = fn
			names = append(names, who)
		}
		if len(names) > 1 {
			return fallback, fmt.Errorf("%s: %d providers %v, choose one", name, len(names), names)
		}
		return chosen, nil
	}
	return p
}

// Observe: everyone hears the event, even when one of them fails.
func Observe[F ~func(context.Context, E) error, E any](in *Set, name string, opts ...Option) *Point[F] {
	p := declare[F](in, name, "observe", opts)
	p.fold = func(all Named[F]) (F, error) {
		return func(ctx context.Context, event E) error {
			var errs []error
			for who, hear := range all {
				if err := hear(ctx, event); err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", who, err))
				}
			}
			return errors.Join(errs...)
		}, nil
	}
	return p
}

// Guard: everyone must agree, and the first refusal wins.
func Guard[F ~func(context.Context, T) error, T any](in *Set, name string, opts ...Option) *Point[F] {
	p := declare[F](in, name, "guard", opts)
	p.fold = func(all Named[F]) (F, error) {
		return func(ctx context.Context, v T) error {
			for who, check := range all {
				if err := check(ctx, v); err != nil {
					return fmt.Errorf("%s refused: %w", who, err)
				}
			}
			return nil
		}, nil
	}
	return p
}

// Filter: a left fold over one value. Each filter gets what the last one returned.
func Filter[F ~func(I, V) V, I, V any](in *Set, name string, opts ...Option) *Point[F] {
	p := declare[F](in, name, "filter", opts)
	p.fold = func(all Named[F]) (F, error) {
		return func(info I, v V) V {
			for _, f := range all {
				v = f(info, v)
			}
			return v
		}, nil
	}
	return p
}

// Around: an onion. The first wrapper added is the outermost layer.
func Around[M ~func(F) F, F any](in *Set, name string, opts ...Option) *Point[M] {
	p := declare[M](in, name, "around", opts)
	p.fold = func(all Named[M]) (M, error) {
		var layers []M
		for _, wrap := range all {
			layers = append(layers, wrap)
		}
		return func(next F) F {
			for _, wrap := range slices.Backward(layers) {
				next = wrap(next)
			}
			return next
		}, nil
	}
	return p
}
