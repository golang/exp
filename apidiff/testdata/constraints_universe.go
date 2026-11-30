// Predeclared types in the terms of constraints.
// The old package declares its own error type, so this is a separate test.
package p

// old
type error int

func F[T ~[]error](x T) {}

// new
// The old error is not the predeclared one.
// i F: changed from func[T ~[]error](T) to func[T ~[]error](T)
func F[T ~[]error](x T) {}
