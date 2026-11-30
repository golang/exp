// Unexported types in the terms of constraints, whose correspondences are
// found after the constraints are compared. The reports must not depend on
// the order of the declarations (see TestTermTypeOrder).
package p

// old
type u1 int
type u2 struct{ X int }
type AA[T u2 | string] struct{}
type BB[T u1 | string] struct{ F u2 }
type Z struct{ F u1 }

// new
// Z makes u1 correspond to v1, so BB corresponds and makes u2 correspond to
// v2, so the constraint of AA changed. The new u2 is a different type.
// i AA: changed from AA[T u2 | string] to AA[T u2 | string]
type v1 int
type u2 struct{ X string }
type v2 struct{ X int }
type AA[T u2 | string] struct{}
type BB[T v1 | string] struct{ F v2 }
type Z struct{ F v1 }

// old
type r1 int
type r2 struct{ X int }
type AR[T r2 | string] struct{}
type BR[T r1 | string] struct{ F r2 }
type ZR struct{ F r1 }

// new
// OK: renamed through a chain of two types
type s1 int
type s2 struct{ X int }
type AR[T s2 | string] struct{}
type BR[T s1 | string] struct{ F s2 }
type ZR struct{ F s1 }

// old
type tw int
type w struct{ X int }
type GW[T tw | string] struct{ F w }
type KW[T w | int] struct{}
type ZW struct{ F tw }

// new
// ZW makes tw correspond to tx, so the constraint of GW changed. So GW does
// not correspond, its fields are not compared, and nothing makes w
// correspond to w2.
// i GW: changed from GW[T tw | string] to GW[T tw | string]
// i KW: changed from KW[T w | int] to KW[T w2 | int]
type tw int
type tx int
type w2 struct{ X string }
type GW[T tw | string] struct{ F w2 }
type KW[T w2 | int] struct{}
type ZW struct{ F tx }

// old
type ty int
type y struct{ X int }
type ZZ[T ty | string] struct{ F y }
type KY[T y | int] struct{}
type ZY struct{ F ty }

// new
// The same, with GW renamed to ZZ, so that it is checked last.
// i ZZ: changed from ZZ[T ty | string] to ZZ[T ty | string]
// i KY: changed from KY[T y | int] to KY[T y2 | int]
type ty int
type tz int
type y2 struct{ X string }
type ZZ[T ty | string] struct{ F y2 }
type KY[T y2 | int] struct{}
type ZY struct{ F tz }

// old
type q int
type m struct{ X int }
type AM[T m | int] struct{}
type GM[T q | string] struct{ F m }

// new
// OK: nothing makes q correspond, so it is paired with the new q. Then GM
// corresponds and makes m correspond to m2, though AM is checked first.
type q int
type m2 struct{ X int }
type AM[T m2 | int] struct{}
type GM[T q | string] struct{ F m2 }

// old
type p1 int
type GP[T p1 | string] struct{ F p1 }
type XP struct{ F GP[string] }

// new
// Stricter than necessary: the fields of GP are compared only if its
// constraint matches, so they do not make p1 correspond to p2, and nothing
// else does.
// i GP: changed from GP[T p1 | string] to GP[T p2 | string]
// i XP.F: changed from GP[string] to GP[string]
type p2 int
type GP[T p2 | string] struct{ F p2 }
type XP struct{ F GP[string] }
