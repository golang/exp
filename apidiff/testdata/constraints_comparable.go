// Terms that are strictly comparable only for some type arguments, in
// constraints that embed comparable.
package p

// old
func F[E any, S interface {
	comparable
	~struct{ X E }
}](x S) {
}

type C[E any] interface {
	comparable
	~[2]E
}

type C2[E any] interface {
	comparable
	~struct{ X E }
}

type C3[E any] interface {
	comparable
	~[2]E
}

type C4[E any] interface {
	comparable
	~[2]E | ~int
}

func F2[E any, S interface {
	comparable
	~[2]E
}](x S) {
}

func F3[E ~[]int, S interface {
	comparable
	~struct{ X E }
}](x S) {
}

type C5[E ~[]int, T interface{ ~[2]E | ~[3]E }] interface {
	comparable
	~struct{ X T }
}

// new
// F[int](struct{ X int }{1}) no longer compiles.
// i F: changed from func[E any, S interface{comparable; ~struct{X E}}](S) to func[E any, S interface{~int}](S)
func F[E any, S interface{ ~int }](x S) {}

// i C, type set: changed from interface{comparable; ~[2]E} to interface{comparable; ~[3]E}
type C[E any] interface {
	comparable
	~[3]E
}

// i C2, type set: changed from interface{comparable; ~struct{X E}} to interface{comparable; ~struct{Y E}}
type C2[E any] interface {
	comparable
	~struct{ Y E }
}

// OK: renamed type parameter
type C3[T any] interface {
	comparable
	~[2]T
}

// Clients can no longer compare values of a type parameter constrained by C4.
// i C4, type set: changed from interface{comparable; ~[2]E | ~int} to interface{~[2]E | ~int}
type C4[E any] interface{ ~[2]E | ~int }

// go/types cannot infer E from the old constraint, so it is not lost.
// c F2: changed from func[E any, S interface{comparable; ~[2]E}](S) to func[E, S any](S)
func F2[E, S any](x S) {}

// No type argument for E is comparable, so the old type set is empty.
// c F3: changed from func[E ~[]int, S interface{comparable; ~struct{X E}}](S) to func[E ~[]int, S interface{~int}](S)
func F3[E ~[]int, S interface{ ~int }](x S) {}

// OK: no type argument for T is comparable, though T is reached twice, so
// both type sets are empty.
type C5[E ~[]int, T interface{ ~[2]E | ~[3]E }] interface {
	comparable
	~struct{ Y T }
}
