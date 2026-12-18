// Package point declares extension points: named places where other code plugs in.
package point

import (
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
}

// Info describes the point.
func (p *Point[F]) Info() Info {
	return p.info
}

// Declared is a point with its type erased.
type Declared interface {
	Info() Info
}

// Set is every point we declare.
type Set struct {
	points []Declared
}

// NewSet makes an empty set.
func NewSet() *Set {
	return &Set{}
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
	p := &Point[F]{info: Info{Name: name, Kind: kind}}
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
