// Aliases and constraints.
package p

import "strings"

// old
type GA[T any] = []T

type a int

func FS[T ~struct{ a }](x T) {}
func Use(x a)                {}

type C int
type A interface{ C | string }

type G[T, U any] struct{}
type I interface{ G[int, string] }

// both
var _ strings.Builder

// new
// The message shows the type parameters, since only they changed.
// i GA: changed from GA[T any] to GA[T comparable]
type GA[T comparable] = []T

// OK: the embedded field still has type b, though it is named a.
type b int
type a = b

func FS[T ~struct{ a }](x T) {}
func Use(x b)                {}

// C cannot correspond to a type of another package.
// i C: changed from C to strings.Builder
// i A, type set: changed from interface{C | string} to interface{strings.Builder | string}
type C = strings.Builder
type A interface{ strings.Builder | string }

// G[int, string] is H[string, int].
// i G: changed from G[T, U any] to H[U, T]
// i I, type set: changed from interface{G[int, string]} to interface{H[int, string]}
// c H: added
type H[T, U any] struct{}
type G[T, U any] = H[U, T]
type I interface{ H[int, string] }
