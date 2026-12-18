//go:build ignore

// The six signatures this series set out to read and write.
package point

func Observe[F ~func(context.Context, E) error, E any](in *Set, name string, opts ...Option) *Point[F]
func Guard[F ~func(context.Context, T) error, T any](in *Set, name string, opts ...Option) *Point[F]
func Filter[F ~func(I, V) V, I, V any](in *Set, name string, opts ...Option) *Point[F]
func Slot[F any](in *Set, name string, fallback F, opts ...Option) *Point[F]
func Around[M ~func(F) F, F any](in *Set, name string, opts ...Option) *Point[M]
func Provide[T any](in *Set, name string, opts ...Option) *Point[T]
