package p

// Here the same alias refers to different types in old and new.
// We correctly detect the problem, but the message is poor.

// both
type t1 int
type t2 bool

// old
type A = t1

// new
// i t1: changed from int to bool
type A = t2

// old
type B = int

// new
// i B: changed from int to B
type B int

// old
type C int

// new
// OK: merging types
type C = int

// both
// OK: identical (but this fails on 07ab4e7)
type TypedBucketRateLimiter[T comparable] struct{}
type BucketRateLimiter = TypedBucketRateLimiter[any]

// Check that we deal properly with method receivers that are aliases.

// both
type t3 int
type R = t3

// old
// i R.M: removed
// i (*R).P: removed
func (R) M()  {}
func (*R) P() {}

// Generic type aliases:

// both
// OK: identical generic alias
type GA[T any] = []T

// old
type GA2[T any] = []T
type GA3[T, U comparable] = map[T]U

// new
// OK: type param rename
type GA2[U any] = []U

// i GA3: changed from map[T]U to map[U]T
type GA3[T, U comparable] = map[U]T

// TODO: handle an unexported generic type aliased by an exported generic alias
// and then replaced by a defined generic type of the same name:
//
//	// old
//	type s[T any] struct{ X T }
//	type A[T any] = s[T]
//
//	// new
//	type A[T any] struct{ X T }
