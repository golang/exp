package p

import (
	"cmp"
	"strings"
)

//// Constraints of type parameters

// old
func TP1[T ~int | ~float64](x T)              {}
func TP2[T ~int | ~int64 | ~float64](x T)     {}
func TP3[T comparable](x T)                   {}
func TP4[T intStringer](x T)                  {}
func TP5[T ~int](x T)                         {}
func TP6[S ~[]E, E any](s S)                  {}
func TP7[S ~[]E, E any](s S)                  {}
func TP8[M map[K]V, K comparable, V any](m M) {}
func TP9[T ~int | ~string](x T)               {}
func TP10[T interface{ comparable }](x T)     {}
func TP11[T ~int | ~string](x T)              {}
func TP12[T cmp.Ordered](x T)                 {}

func TP14[T interface{ Get() E }, E any](x T) {}
func TP15[T interface{ Less(T) bool }](x T)   {}
func TP16[T ~struct{ X int }](x T)            {}
func TP17[F ~func(x int)](f F)                {}
func TP18[S ~func(func(E) bool), E any](s S)  {}
func TP19[T ~struct{ b byte }](x T)           {}

type TT1[T comparable] struct{}
type TT2[T ~int] struct{}
type TT3[S ~[]E, E any] struct{}
type TT4[S ~[]E, E any] struct{}
type Box[T comparable] struct{ V T }
type Box2[T comparable] struct{ V T }

func NewBox[T comparable](v T) Box[T] { return Box[T]{v} }

type Elems[E any] interface{ ~[]E }

type Celsius int

type Zed int

type ta int

func Z(x ta) {}

type ua int

func Z1(x ua)               {}
func A1[T ua | string](x T) {}

type a int

func FS[T ~struct{ a }](x T) {}
func Use(x a)                {}

func FP[T strings.Reader | int](x T) {}

func FI[T ~[]interface{ M(E) }, E any](x T) {}
func GI[T ~[]interface{ M(x int) }](x T)    {}
func HI[T ~[]interface{ M(byte) }](x T)     {}

type GA[T comparable] = []T

type rr[T interface{ ~[]rr[T] | ~int }] struct{ v T }

func FRR[T interface{ ~[]rr[T] | ~int }](x rr[T]) {}

// both
func TP13[T cmp.Ordered](x T) {}

type Rec[T interface{ ~[]Rec[T] }] struct{ v T }

func FRec[T interface{ ~[]Rec[T] }](x Rec[T]) {}

func TP20[T Celsius | string](x T) {}

type AZ interface{ Zed | ~float64 }

func G[T ta | string](x T) {}

type KeyTP interface{ ~int | ~string }

type intStringer interface {
	~int
	String() string
}

type ordered interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |
		~float32 | ~float64 |
		~string
}

var _ strings.Reader

// new
// Loosening a constraint is compatible.
// c TP1: changed from func[T ~int | ~float64](T) to func[T ~int | ~float64 | ~int32](T)
func TP1[T ~int | ~float64 | ~int32](x T) {}

// i TP2: changed from func[T ~int | ~int64 | ~float64](T) to func[T ~int | ~int64](T)
func TP2[T ~int | ~int64](x T) {}

// c TP3: changed from func[T comparable](T) to func[T any](T)
func TP3[T any](x T) {}

// c TP4: changed from func[T intStringer](T) to func[T ~int](T)
func TP4[T ~int](x T) {}

// i TP5: changed from func[T ~int](T) to func[T intStringer](T)
func TP5[T intStringer](x T) {}

// Loosening a constraint whose core type mentions a type parameter
// can break type inference: TP6(s) can no longer infer E.
// i TP6: changed from func[S ~[]E, E any](S) to func[S, E any](S)
func TP6[S any, E any](s S) {}

// OK: renamed type parameters
func TP7[Slice ~[]Elem, Elem any](s Slice) {}

// Adding ~ keeps the core type, so K and V are still inferred.
// c TP8: changed from func[M map[K]V, K comparable, V any](M) to func[M ~map[K]V, K comparable, V any](M)
func TP8[M ~map[K]V, K comparable, V any](m M) {}

// OK: reordered terms
func TP9[T ~string | ~int](x T) {}

// OK: equivalent constraints
func TP10[T comparable](x T) {}
func TP11[T KeyTP](x T)      {}
func TP12[T ordered](x T)    {}

// Constraint methods can drive inference too: TP14(x) can no longer infer E.
// i TP14: changed from func[T interface{Get() E}, E any](T) to func[T, E any](T)
func TP14[T, E any](x T) {}

// c TP15: changed from func[T interface{Less(T) bool}](T) to func[T any](T)
func TP15[T any](x T) {}

// c TP16: changed from func[T ~struct{X int}](T) to func[T any](T)
func TP16[T any](x T) {}

// OK: renamed parameters and type parameters, and byte for uint8
func TP17[F ~func(y int)](f F)               {}
func TP18[S ~func(func(X) bool), X any](s S) {}
func TP19[T ~struct{ b uint8 }](x T)         {}

// c TT1, type parameters: changed from TT1[T comparable] to TT1[T any]
type TT1[T any] struct{}

// i TT2: changed from TT2[T ~int] to TT2[T int]
type TT2[T int] struct{}

// Type arguments of generic types are never inferred.
// c TT3, type parameters: changed from TT3[S ~[]E, E any] to TT3[S, E any]
type TT3[S any, E any] struct{}

// OK: renamed type parameters
type TT4[Slice ~[]Elem, Elem any] struct{}

type Elems[Elem any] interface{ ~[]Elem }

// The rest of the type is checked under the old constraints,
// so Box[int] stays comparable but Box2[int] does not.
// c Box, type parameters: changed from Box[T comparable] to Box[T any]
type Box[T any] struct{ V T }

// c NewBox: changed from func[T comparable](T) Box[T] to func[T any](T) Box[T]
func NewBox[T any](v T) Box[T] { return Box[T]{v} }

// c Box2, type parameters: changed from Box2[T comparable] to Box2[T any]
// i Box2: old is comparable, new is not
// c Box2.F: added
type Box2[T any] struct {
	V T
	F func()
}

// OK: Celsius corresponds to celsius
type celsius int
type Celsius = celsius

// OK, though AZ is checked before Zed
type zed int
type Zed = zed

// Z makes the old ta correspond to the new tc, so the constraint of G
// changed, though G is checked first. Matching terms does not make the old
// ta correspond to the new ta, so Z is not reported.
// i G: changed from func[T ta | string](T) to func[T ta | string](T)
type tc int
type ta int

func Z(x tc) {}

// OK: Z1 makes ua correspond to uc, though A1 is checked first
type uc int

func Z1(x uc)               {}
func A1[T uc | string](x T) {}

// OK: Use makes a correspond to b, and an embedded field is named by its type
type b int

func FS[T ~struct{ b }](x T) {}
func Use(x b)                {}

// The unexported fields of strings.Reader are not those of this package.
// i FP: changed from func[T strings.Reader | int](T) to func[T ~struct{s string; i int64; prevRune int} | int](T)
func FP[T ~struct {
	s        string
	i        int64
	prevRune int
} | int](x T) {
}

// OK: renamed type parameters and parameters, and uint8 for byte, in methods
func FI[T ~[]interface{ M(X) }, X any](x T) {}
func GI[T ~[]interface{ M(y int) }](x T)    {}
func HI[T ~[]interface{ M(uint8) }](x T)    {}

// Type arguments of generic aliases are never inferred.
// c GA: changed from GA[T comparable] to GA[T any]
type GA[T any] = []T

// The constraint of rr changed, so rr does not correspond, and FRR changed.
// i FRR: changed from func[T interface{~[]rr[T] | ~int}](rr[T]) to func[T interface{~[]rr[T]}](rr[T])
type rr[T interface{ ~[]rr[T] }] struct{ v T }

func FRR[T interface{ ~[]rr[T] }](x rr[T]) {}

//// Unexported constraints
// Clients cannot use them in their own code,
// so changes follow the rules for type parameters.

// old
type number interface{ ~int | ~int64 }
type small interface{ ~float32 | ~complex64 }
type flt interface{ ~float32 | ~float64 }
type nums[T any] interface{ ~float32 | ~float64 }
type elems[E any] interface{ ~[]E }

// both
func Abs[T number](x T) {}
func Neg[T small](x T)  {}

type Flt = flt
type Nums = nums[int]

func Clip2[S elems[E], E any](s S) {}

// new
// c number, type set: changed from interface{~int | ~int64} to interface{~int | ~int64 | ~float64}
type number interface{ ~int | ~int64 | ~float64 }

// i small, type set: changed from interface{~float32 | ~complex64} to interface{~float32}
type small interface{ ~float32 }

// Clients can use flt by the name Flt.
// i flt, type set: changed from interface{~float32 | ~float64} to interface{~float32 | ~float64 | ~int}
type flt interface{ ~float32 | ~float64 | ~int }

// i nums, type set: changed from interface{~float32 | ~float64} to interface{~float32 | ~float64 | ~int}
type nums[T any] interface{ ~float32 | ~float64 | ~int }

// Clip2(s) can no longer infer E.
// c elems, type set: changed from interface{~[]E} to interface{~[]E | ~string}
// i Clip2: changed constraint breaks type inference
type elems[E any] interface{ ~[]E | ~string }

//// Exported constraints
// Clients can use them to constrain their own type parameters,
// so adding a type is compatible only if it supports everything
// that the old types do.

// old
type Signed interface{ ~int16 | ~int32 }
type Number interface{ ~float32 | ~float64 }
type Small interface{ ~int8 | ~int16 }
type Key interface{ ~bool | ~string }
type Count interface{ ~uint }
type Ints interface{ ~uint8 | ~uint32 }
type Integer interface{ signed | ~uint8 }
type Comp interface{ ~int | ~string }
type Shrink interface{ ~int64 | ~[]byte }
type Methods interface{ M() }
type Eq interface{ comparable }
type Str interface{ String() string }
type Both interface {
	interface{ ~int | ~string }
	interface{ ~int | ~float64 }
}
type Handle interface{ ~uintptr }

// both
type signed interface{ ~int8 }

type ID uint32

type HandleOrName interface{ ~uintptr | ~string }

// new
// c Signed, type set: changed from interface{~int16 | ~int32} to interface{~int16 | ~int32 | ~int64}
type Signed interface{ ~int16 | ~int32 | ~int64 }

// x * 0.5 no longer compiles for T Number.
// i Number, type set: changed from interface{~float32 | ~float64} to interface{~float32 | ~float64 | ~int}
type Number interface{ ~float32 | ~float64 | ~int }

// T(-1) no longer compiles for T Small.
// i Small, type set: changed from interface{~int8 | ~int16} to interface{~int8 | ~int16 | ~uint8}
type Small interface{ ~int8 | ~int16 | ~uint8 }

// a == b no longer compiles for T Key.
// i Key, type set: changed from interface{~bool | ~string} to interface{~bool | ~string | ~[]byte}
type Key interface{ ~bool | ~string | ~[]byte }

// for range n no longer compiles for n of type T Count.
// i Count, type set: changed from interface{~uint} to interface{~uint | ~uint64}
type Count interface{ ~uint | ~uint64 }

// i Ints, type set: changed from interface{~uint8 | ~uint32} to interface{~uint8}
// i ID: no longer implements Ints
type Ints interface{ ~uint8 }

// c Integer, type set: changed from interface{signed | ~uint8} to interface{~int8 | ~uint8 | ~uint16}
type Integer interface{ ~int8 | ~uint8 | ~uint16 }

// OK: all types in the union are comparable
type Comp interface {
	comparable
	~int | ~string
}

// i Shrink, type set: changed from interface{~int64 | ~[]byte} to interface{comparable; ~int64 | ~[]byte}
type Shrink interface {
	comparable
	~int64 | ~[]byte
}

// Methods can no longer be used as a type.
// i Methods, type set: changed from interface{M()} to interface{M(); comparable}
type Methods interface {
	comparable
	M()
}

// a == b no longer compiles for T Eq.
// i Eq, type set: changed from interface{comparable} to interface{}
type Eq interface{}

// i Str, type set: changed from interface{String() string} to interface{String() string; ~int}
type Str interface {
	~int
	String() string
}

// OK: same type set
type Both interface{ ~int }

// Constraints are interfaces, so the whole-package check applies to them too.
// i Handle, type set: changed from interface{~uintptr} to interface{~uintptr | ~uint64}
// i Handle: no longer implements HandleOrName
type Handle interface{ ~uintptr | ~uint64 }

//// Named types in terms

// old
type A interface{ C | string }
type C int

type A2 interface{ C2 | string }
type C2 struct{}

type u struct{ X int }

type tw int
type GW[T tw | string] struct{ F w }
type w struct{ X int }

func ZW(x tw)           {}
func KW[T w | int](x T) {}

// both
type AU interface{ u }

// new
// OK: C is int, though A is checked first
type A interface{ int | string }
type C = int

// OK: C2 is gen[int], though A2 is checked first.
// C2 itself is reported because establishCorrespondence does not let a
// non-generic type correspond to an instance of a generic one.
// i C2: changed from C2 to gen[int]
type A2 interface{ C2 | string }
type gen[T any] struct{}
type C2 = gen[int]

// Nothing else makes u correspond, so it is paired with the new u, which is
// also in a term, and checked.
// i u.X: changed from int to string
type u struct{ X string }

// ZW makes tw correspond to tx, so the constraint of GW changed, though GW
// is checked first. So GW does not correspond, and its fields are not
// compared. Nothing else makes w correspond to w2, so KW changed.
// i GW: changed from GW[T tw | string] to GW[T tw | string]
// i KW: changed from func[T w | int](T) to func[T w2 | int](T)
type tw int
type tx int
type GW[T tw | string] struct{ F w2 }
type w2 struct{ X string }

func ZW(x tx)            {}
func KW[T w2 | int](x T) {}
