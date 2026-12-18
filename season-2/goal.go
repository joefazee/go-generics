//go:build ignore

// The line this series teaches you to read, and then to write.
package main

func Observe[F ~func(context.Context, E) error, E any](in *Set, name string, opts ...Option) *Point[F]
