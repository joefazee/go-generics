// Package point declares extension points: named places where other code plugs in.
package point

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
