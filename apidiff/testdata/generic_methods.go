package p

// Generic methods:

// both
type S struct{}

// old
func (S) M1[T any](x T) T { return x }
func (S) M2[T any](x T)   {}
func (S) M4[T any](x T)   {}

func (S) M5[T comparable](x T) {}

// new
// OK: type param rename
func (S) M1[U any](x U) U { return x }

// i S.M2: changed from func[T any](T) to func[T comparable](T)
func (S) M2[T comparable](x T) {}

// c S.M3: added
func (S) M3[T any](x T) {}

// i S.M4: removed

// c S.M5: changed from func[T comparable](T) to func[T any](T)
func (S) M5[T any](x T) {}

// Generic methods on generic types:

// both
type C[X any] interface {
	~[]X
}

type GR[R any] struct{}

// old
func (GR[R]) M1[T any](x R, y T) (R, T)  { return x, y }
func (GR[R]) M2[T any](x R, y T)         {}
func (GR[R]) M3[T any, U C[R]](x T, y U) {}
func (GR[R]) M4[T any](x R, y T)         {}

func (GR[R]) M5[B ~[]R](b B) {}

// new
// OK: receiver and method type param rename
func (GR[R2]) M1[T2 any](x R2, y T2) (R2, T2) { return x, y }

// i GR[R].M2: changed from func[T any](R, T) to func[T any](T, R)
func (GR[R]) M2[T any](x T, y R) {}

// i GR[R].M3: changed from func[T any, U C[R]](T, U) to func[T any, U C[T]](T, U)
func (GR[R]) M3[T any, U C[T]](x T, y U) {}

// i GR[R].M4: changed from func[T any](R, T) to func[T comparable](R, T)
func (GR[R]) M4[T comparable](x R, y T) {}

// The receiver fixes R, so B's constraint does not drive inference.
// c GR[R].M5: changed from func[B ~[]R](B) to func[B any](B)
func (GR[R]) M5[B any](b B) {}

// old
type embedG struct{}

func (embedG) M[T any](x U2, y T) {}

type U1 struct{ embedG }
type U2 struct{ embedG }

// new
// OK: replacing embedded generic method with direct methods
type U1 struct{}

func (U1) M[T any](x U2, y T) {}

type U2 struct{}

func (U2) M[T any](x U2, y T) {}

// Generic methods that instantiate their receiver type (go.dev/issue/83666):

// both
type Builder[T any] struct{}

// old
func (b *Builder[T]) WhereHas[R any](query func(*Builder[R]) *Builder[R]) *Builder[T] {
	return b
}
func (b *Builder[T]) Swap[R any](query func(*Builder[R]) *Builder[T]) {}

// new
// OK: receiver and method type param rename
func (b *Builder[T2]) WhereHas[R2 any](query func(*Builder[R2]) *Builder[R2]) *Builder[T2] {
	return b
}

// i (*Builder[T]).Swap: changed from func[R any](func(*Builder[R]) *Builder[T]) to func[R any](func(*Builder[T]) *Builder[R])
func (b *Builder[T]) Swap[R any](query func(*Builder[T]) *Builder[R]) {}

// Mutually recursive generic methods instantiating each other's receiver types:

// both
type MutA[T any] struct{}
type MutB[T any] struct{}

func (*MutA[T]) M[R any](*MutB[R]) {}
func (*MutB[T]) N[R any](*MutA[R]) {}

// Indirect recursion via a wrapper generic type:

// both
type Wrap[T any] struct {
	B *WrapBuilder[T]
}
type WrapBuilder[T any] struct{}

func (*WrapBuilder[T]) M[R any](Wrap[R]) {}

// Unexported generic type whose generic method instantiates itself, exposed
// only via an instantiated return type:

// old
type unexportedBuilder[T any] struct{}

func (*unexportedBuilder[T]) M[R any](*unexportedBuilder[R]) {}
func (*unexportedBuilder[T]) Bad[R any](R)                   {}

func NewUnexportedBuilder[T any]() *unexportedBuilder[T] { return nil }

// new
type unexportedBuilder[T any] struct{}

func (*unexportedBuilder[T]) M[R any](*unexportedBuilder[R]) {}

// i (*unexportedBuilder[T]).Bad: changed from func[R any](R) to func[R comparable](R)
func (*unexportedBuilder[T]) Bad[R comparable](R) {}

func NewUnexportedBuilder[T any]() *unexportedBuilder[T] { return nil }

// Promoted generic method whose signature instantiates a generic type:

// both
type Box[T any] struct{}

// old
type embedG2 struct{}

func (embedG2) M[T any](x Box[T]) {}

type U3 struct{ embedG2 }
type U4 struct{ embedG2 }

// new
// OK: replacing embedded generic method with direct methods
type U3 struct{}

func (U3) M[T any](x Box[T]) {}

type U4 struct{}

func (U4) M[T any](x Box[T]) {}
