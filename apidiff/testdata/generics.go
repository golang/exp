package p

//// Generics

// old
type G[T any] []T

// new
// OK: param name change
type G[A any] []A

// old
type GM[A, B comparable] map[A]B

// new
// i GM: changed from map[A]B to map[B]A
type GM[A, B comparable] map[B]A

// old
type GT[V any] struct {
}

func (GT[V]) M(*GT[V]) {}

// new
// OK
type GT[V any] struct {
}

func (GT[V]) M(*GT[V]) {}

// old
type GT2[V any] struct {
}

func (GT2[V]) M(*GT2[V]) {}

// new
// i GT2: changed from GT2[V any] to GT2[V comparable]
type GT2[V comparable] struct {
}

func (GT2[V]) M(*GT2[V]) {}

// both
type custom interface {
	int
}

type GT3[E custom] map[E]int

// Instantiated types:
// Two instantiations of generic types
// with different type parameters are different.

// both
type H[T any] []T

// old
var V1 H[int]

type T int

var V2 H[T]

// new
// i V1: changed from H[int] to H[bool]
var V1 H[bool]

// i T: changed from int to bool
type T bool

// OK: we reported on T, so we don't need to here.
var V2 H[T]

// old
type t int

// new
// i t: changed from int to byte
type t byte

// both
var V3 H[t]

// Generic functions:

// old
func GF1[T any](x T) T { return x }
func GF2[T any](x T)   {}

// new
// OK: type param rename
func GF1[U any](x U) U { return x }

// i GF2: changed from func[T any](T) to func[T comparable](T)
func GF2[T comparable](x T) {}

// Changing a generic type that is also instantiated should report only once,
// on the uninstantiated generic declaration.

// old
type InstChange[T any] struct {
	X T
}

func (*InstChange[T]) M(T) {}

var VInst InstChange[int]

// new
type InstChange[T any] struct {
	// i InstChange.X: changed from T to bool
	X bool
}

// i (*InstChange[T]).M: changed from func(T) to func(bool)
func (*InstChange[T]) M(bool) {}

var VInst InstChange[int]

// A type parameter constraint may refer to the generic type being declared
// (go.dev/issue/84053).

// both
type SelfRef[T SelfRef[T]] interface{ Foo() T }

// old
type SelfRef2[T SelfRef2[T]] interface{ Foo() T }

// new
// c SelfRef2, type parameters: changed from SelfRef2[T SelfRef2[T]] to SelfRef2[T any]
type SelfRef2[T any] interface{ Foo() T }

// old
type SelfRef4[T any] interface{ Foo() T }

// new
// i SelfRef4: changed from SelfRef4[T any] to SelfRef4[T SelfRef4[T]]
type SelfRef4[T SelfRef4[T]] interface{ Foo() T }

// old
type SelfRef3[T SelfRef3[T]] interface{ Foo() T }

// new
type SelfRef3[T SelfRef3[T]] interface {
	Foo() T
	// i SelfRef3[T SelfRef3[T]].Bar: added
	Bar()
}

// Constraints may also be mutually recursive.

// both
type MutRef1[T MutRef2[T]] interface{ Foo() T }
type MutRef2[T MutRef1[T]] interface{ Foo() T }
