package apidiff

import (
	"fmt"
	"go/types"
	"maps"
	"slices"
	"strings"
)

// A change describes how a constraint, or a type with constraints, changed.
// Larger values are bigger changes.
type change int

const (
	unchanged change = iota
	loosened         // the new constraint is satisfied by more types
	// The constraints correspond, but type inference cannot use the new one,
	// because a named constraint changed.
	breaksInference
	changed
)

// compareConstraints compares the constraints of corresponding type parameters.
// Loosening a constraint cannot make a type argument invalid, because every
// type that satisfied the old constraint satisfies the new one.
// If inferred is not nil, it holds the type parameters whose type arguments
// may be inferred, and loosening must not break that. If it does, the result
// is changed, or breaksInference if the constraints still correspond, which
// means a named constraint changed.
func (d *differ) compareConstraints(old, new *types.TypeParam, env *typeParamEnv, inferred *types.TypeParamList) change {
	oi := old.Constraint().Underlying().(*types.Interface)
	ni := new.Constraint().Underlying().(*types.Interface)
	if d.corr(old.Constraint(), new.Constraint(), nil, env) {
		// A change to a named constraint is reported on its declaration,
		// but it can still break inference here.
		if d.losesInference(old, oi, ni, env, inferred) {
			return breaksInference
		}
		return unchanged
	}
	// The constraints may still have the same type set, as with comparable
	// and interface{ comparable }, or the new one may be looser.
	removed := map[string]*types.Func{} // methods of old that new lacks
	for m := range oi.Methods() {
		removed[d.methodID(m)] = m
	}
	// The new constraint may remove methods, but not add or change them.
	for nm := range ni.Methods() {
		om := removed[d.methodID(nm)]
		if om == nil || !d.corr(om.Type(), nm.Type(), nil, env) {
			return changed
		}
		delete(removed, d.methodID(nm))
	}
	c := compareTypeSets(d.typeSetOf(oi, env), d.typeSetOf(ni, env))
	if c == unchanged && len(removed) > 0 {
		c = loosened
	}
	if c == loosened && d.losesInference(old, oi, ni, env, inferred) {
		return changed
	}
	return c
}

// losesInference reports whether type inference can use the old constraint oi
// of tparam, but not the new constraint ni, to infer the type arguments of other
// type parameters in inferred. Inference uses the core type and the methods of a
// constraint, as in [S ~[]E, E any] or [T interface{ Get() E }, E any].
func (d *differ) losesInference(tparam *types.TypeParam, oi, ni *types.Interface, env *typeParamEnv, inferred *types.TypeParamList) bool {
	if inferred == nil {
		return false
	}
	// If ni has a core type and is looser than oi, it is oi's.
	core, _ := coreType(d.typeSetOf(oi, env))
	if newCore, _ := coreType(d.typeSetOf(ni, env)); core != nil && newCore == nil && mentionsTypeParam(core, inferred, tparam) {
		return true
	}
	newMethods := map[string]bool{}
	for m := range ni.Methods() {
		newMethods[d.methodID(m)] = true
	}
	for m := range oi.Methods() {
		if !newMethods[d.methodID(m)] && mentionsTypeParam(m.Type(), inferred, tparam) {
			return true
		}
	}
	return false
}

// checkCompatibleTypeSet checks the type sets of the old and new interfaces
// of otn. Loosening the type set of an interface that clients cannot name is
// compatible, because it can only constrain the package's own type parameters.
// Clients can use one that they can name to constrain their own type
// parameters, so loosening it is compatible only if the new types support the
// operations and constants that the old ones do (see addsOnlyWiderTypes).
func (d *differ) checkCompatibleTypeSet(otn *types.TypeName, old, new *types.Interface, env *typeParamEnv) {
	ots, nts := d.typeSetOf(old, env), d.typeSetOf(new, env)
	c := compareTypeSets(ots, nts)
	if c == loosened && d.nameable(otn) && !addsOnlyWiderTypes(ots, nts) {
		c = changed
	}
	// The part keeps the message apart from "no longer implements" ones.
	switch c {
	case loosened:
		d.typeLoosened(objectWithSide{otn, false}, ", type set", old, new)
	case changed:
		d.typeChanged(objectWithSide{otn, false}, ", type set", old, new)
	}
}

// nameable reports whether clients can refer to the old type name tn: it is
// exported, or an exported alias denotes it.
func (d *differ) nameable(tn *types.TypeName) bool {
	if tn.Exported() {
		return true
	}
	for _, name := range d.old.Scope().Names() {
		a, ok := d.old.Scope().Lookup(name).(*types.TypeName)
		if !ok || !a.Exported() || !a.IsAlias() {
			continue
		}
		if named, ok := types.Unalias(a.Type()).(*types.Named); ok && named.Origin() == tn.Type() {
			return true
		}
	}
	return false
}

// comparableUnderOld reports whether new, which corresponds to old, is
// comparable when its type parameters have the old constraints. Clients can
// only have instantiated it with type arguments that satisfy those.
func comparableUnderOld(old *types.Named, new types.Type) bool {
	if _, ok := new.(*types.Named); !ok || old.TypeParams().Len() == 0 {
		return types.Comparable(new)
	}
	// This follows types.Comparable, with each type parameter of new judged by
	// the old one at its index. Instantiating new with the old type parameters
	// instead can make go/types deadlock on a generic interface that refers to
	// itself through an anonymous interface, which go/types accepts but the
	// compiler does not (go.dev/issue/56103).
	var isComparable func(t types.Type) bool
	isComparable = func(t types.Type) bool {
		if tparam, ok := types.Unalias(t).(*types.TypeParam); ok {
			if tparam.Index() < old.TypeParams().Len() {
				t = old.TypeParams().At(tparam.Index())
			}
			return types.Comparable(t)
		}
		switch u := t.Underlying().(type) {
		case *types.Struct:
			for f := range u.Fields() {
				if !isComparable(f.Type()) {
					return false
				}
			}
			return true
		case *types.Array:
			return isComparable(u.Elem())
		}
		return types.Comparable(t)
	}
	return isComparable(new.Underlying())
}

// compareTypeSets compares the type sets of an old and a new interface.
func compareTypeSets(old, new typeSet) change {
	switch {
	case !subset(old, new):
		return changed
	case subset(new, old):
		return unchanged
	default:
		return loosened
	}
}

// addsOnlyWiderTypes reports whether every type in new that is not in old
// has a basic underlying type of the same kind as, and at least as large as,
// that of some old type (as in compatibleBasics), so that every operator,
// conversion and constant valid for all the old types is valid for it.
// If the old types share an underlying type, the new ones must also have it,
// because operations like ranging over an integer depend on it.
func addsOnlyWiderTypes(old, new typeSet) bool {
	if old.all || new.all || onlyComparable(old) && !onlyComparable(new) {
		return false
	}
	core, coreKey := coreType(old)
	for _, nt := range new.terms {
		if slices.ContainsFunc(old.terms, func(ot term) bool { return includes(ot, nt) }) {
			continue
		}
		if core != nil && nt.underKey != coreKey {
			return false
		}
		if !slices.ContainsFunc(old.terms, func(ot term) bool { return widensBasic(ot, nt) }) {
			return false
		}
	}
	return true
}

// widensBasic reports whether the underlying types of x and y are the same
// basic type, or y's is a larger one of the same kind.
func widensBasic(x, y term) bool {
	xb, ok1 := x.Type().Underlying().(*types.Basic)
	yb, ok2 := y.Type().Underlying().(*types.Basic)
	return ok1 && ok2 && (xb.Kind() == yb.Kind() || compatibleBasics[[2]types.BasicKind{xb.Kind(), yb.Kind()}])
}

// A typeSet is the type set of an interface, apart from its methods.
// It holds all types if all is set, and otherwise the types of its terms.
// If comparable is set, it holds only the strictly comparable ones. As in
// go/types, comparable is not set along with terms that are all strictly
// comparable. Unlike go/types, it is set along with a term that is strictly
// comparable only for some type arguments, as struct{ X E } is for E any:
// go/types drops such a term, though instances of the constraint hold its
// comparable types.
type typeSet struct {
	all        bool
	comparable bool
	terms      []term
}

// A term is a term of a type set, with the keys of its type and of its type's
// underlying type (see typeKey), so that terms of the old and new packages can
// be matched.
type term struct {
	*types.Term
	key, underKey string
}

// typeSetOf returns the type set of iface.
// Unlike go/types, it does not remove redundant terms.
func (d *differ) typeSetOf(iface *types.Interface, env *typeParamEnv) typeSet {
	ts := typeSet{all: true}
	if iface.IsMethodSet() {
		return ts
	}
	for e := range iface.EmbeddedTypes() {
		ts = intersect(ts, d.embeddedTypeSet(e, env))
	}
	// The predeclared comparable has no embedded elements.
	if ts.all && iface.IsComparable() {
		ts.comparable = true
	}
	return ts
}

// embeddedTypeSet returns the type set of t, an element of an interface.
func (d *differ) embeddedTypeSet(t types.Type, env *typeParamEnv) typeSet {
	switch u := t.Underlying().(type) {
	case *types.Interface:
		return d.typeSetOf(u, env)
	case *types.Union:
		var ts typeSet
		for t := range u.Terms() {
			if _, ok := t.Type().Underlying().(*types.Interface); ok {
				ts = union(ts, d.embeddedTypeSet(t.Type(), env))
			} else {
				ts = union(ts, typeSet{terms: []term{d.newTerm(t, env)}})
			}
		}
		return ts
	default:
		return typeSet{terms: []term{d.newTerm(types.NewTerm(false, t), env)}}
	}
}

func (d *differ) newTerm(t *types.Term, env *typeParamEnv) term {
	return term{t, d.typeKey(t.Type(), env), d.typeKey(t.Type().Underlying(), env)}
}

func union(x, y typeSet) typeSet {
	if x.all || y.all {
		return typeSet{all: true} // a union cannot contain comparable
	}
	return typeSet{terms: append(slices.Clip(x.terms), y.terms...)}
}

func intersect(x, y typeSet) typeSet {
	var ts typeSet
	switch {
	case x.all:
		ts = y
	case y.all:
		ts = x
	default:
		// Two terms either are disjoint or one includes the other.
		for _, xt := range x.terms {
			for _, yt := range y.terms {
				if includes(yt, xt) {
					ts.terms = append(ts.terms, xt)
				} else if includes(xt, yt) {
					ts.terms = append(ts.terms, yt)
				}
			}
		}
	}
	if x.comparable || y.comparable {
		if ts.all {
			ts.comparable = true
		} else {
			ts.terms = slices.DeleteFunc(slices.Clone(ts.terms), func(t term) bool { return !mayBeComparable(t.Type()) })
			ts.comparable = !onlyComparable(typeSet{terms: ts.terms})
		}
	}
	return ts
}

// subset reports whether every type in x is in y.
func subset(x, y typeSet) bool {
	switch {
	case y.comparable && !onlyComparable(x):
		return false
	case y.all:
		return true
	case x.all:
		return false
	}
	for _, xt := range x.terms {
		if !slices.ContainsFunc(y.terms, func(yt term) bool { return includes(yt, xt) }) {
			return false
		}
	}
	return true
}

// includes reports whether every type in term y is in term x.
// The terms may come from either package.
func includes(x, y term) bool {
	if x.Tilde() {
		return x.key == y.underKey
	}
	return !y.Tilde() && x.key == y.key
}

// coreType returns the underlying type of all the types in ts and its key,
// or nil if there is none. If ts is limited to comparable types, go/types
// sees no types in it (see typeSet), so it has none.
func coreType(ts typeSet) (types.Type, string) {
	if ts.all || ts.comparable || len(ts.terms) == 0 {
		return nil, ""
	}
	for _, t := range ts.terms[1:] {
		if t.underKey != ts.terms[0].underKey {
			return nil, ""
		}
	}
	return ts.terms[0].Type().Underlying(), ts.terms[0].underKey
}

var universeComparable = types.Universe.Lookup("comparable").Type().Underlying().(*types.Interface)

// onlyComparable reports whether every type in ts is strictly comparable,
// and so in the type set of comparable. (A type argument only needs to be
// comparable to satisfy comparable, so this is conservative for constraints
// with terms like ~[2]any.)
func onlyComparable(ts typeSet) bool {
	return ts.comparable || !ts.all && !slices.ContainsFunc(ts.terms, func(t term) bool {
		return !types.Implements(t.Type(), universeComparable)
	})
}

// mayBeComparable reports whether t is strictly comparable, at least for
// some type arguments, as struct{ X E } is for E any. [2][]E is not.
func mayBeComparable(t types.Type) bool {
	// The type parameters whose constraints are being checked. A cycle
	// through one counts as yes.
	checking := map[*types.TypeParam]bool{}
	var may func(t types.Type) bool
	// holds reports whether the type set of iface may hold such a type.
	var holds func(iface *types.Interface) bool
	may = func(t types.Type) bool {
		if tparam, ok := types.Unalias(t).(*types.TypeParam); ok {
			if checking[tparam] {
				return true
			}
			checking[tparam] = true
			defer delete(checking, tparam)
			return holds(tparam.Constraint().Underlying().(*types.Interface))
		}
		switch u := t.Underlying().(type) {
		case *types.Struct:
			for f := range u.Fields() {
				if !may(f.Type()) {
					return false
				}
			}
			return true
		case *types.Array:
			return may(u.Elem())
		}
		return types.Implements(t, universeComparable)
	}
	holds = func(iface *types.Interface) bool {
		for e := range iface.EmbeddedTypes() {
			ok := false
			switch u := e.Underlying().(type) {
			case *types.Interface:
				ok = holds(u)
			case *types.Union:
				for term := range u.Terms() {
					if i, isIface := term.Type().Underlying().(*types.Interface); isIface {
						ok = ok || holds(i)
					} else {
						ok = ok || may(term.Type())
					}
				}
			default:
				ok = may(e)
			}
			if !ok {
				return false
			}
		}
		return true
	}
	return may(t)
}

// mentionsTypeParam reports whether t refers to a type parameter in list,
// other than self.
func mentionsTypeParam(t types.Type, list *types.TypeParamList, self *types.TypeParam) bool {
	// The methods of an interface include promoted ones, so an interface
	// can contain itself, as interface{ R } does in
	// type R interface{ Self() interface{ R } }.
	seen := map[*types.Interface]bool{}
	var mentions func(t types.Type) bool
	mentions = func(t types.Type) bool {
		switch t := types.Unalias(t).(type) {
		case *types.TypeParam:
			for tparam := range list.TypeParams() {
				if t == tparam && t != self {
					return true
				}
			}
		case *types.Pointer:
			return mentions(t.Elem())
		case *types.Slice:
			return mentions(t.Elem())
		case *types.Array:
			return mentions(t.Elem())
		case *types.Chan:
			return mentions(t.Elem())
		case *types.Map:
			return mentions(t.Key()) || mentions(t.Elem())
		case *types.Named:
			for arg := range t.TypeArgs().Types() {
				if mentions(arg) {
					return true
				}
			}
		case *types.Signature:
			return mentions(t.Params()) || mentions(t.Results())
		case *types.Tuple:
			for v := range t.Variables() {
				if mentions(v.Type()) {
					return true
				}
			}
		case *types.Struct:
			for f := range t.Fields() {
				if mentions(f.Type()) {
					return true
				}
			}
		case *types.Interface:
			if seen[t] {
				return false
			}
			seen[t] = true
			for m := range t.Methods() {
				if mentions(m.Type()) {
					return true
				}
			}
			for e := range t.EmbeddedTypes() {
				if mentions(e) {
					return true
				}
			}
		case *types.Union:
			for term := range t.Terms() {
				if mentions(term.Type()) {
					return true
				}
			}
		}
		return false
	}
	return mentions(t)
}

// typeKey returns a string that identifies t in both the old and new
// packages, so that terms of old and new constraints can be matched without
// establishing correspondences (corr has side effects). An old type parameter
// is identified by the new one that env maps it to, as in corr. Named types of
// the new package are identified by name, and those of the old package by
// their corresponding new type (see counterpart). An old named type whose
// counterpart is not known matches no new type.
func (d *differ) typeKey(t types.Type, env *typeParamEnv) string {
	// The interfaces being keyed, innermost last. An interface can contain
	// itself through promoted methods (see mentionsTypeParam).
	var ifaces []*types.Interface
	var key func(t types.Type) string
	key = func(t types.Type) string {
		switch t := types.Unalias(t).(type) {
		case *types.Basic:
			return types.Typ[t.Kind()].String() // byte is uint8
		case *types.Pointer:
			return "*" + key(t.Elem())
		case *types.Slice:
			return "[]" + key(t.Elem())
		case *types.Array:
			return fmt.Sprintf("[%d]%s", t.Len(), key(t.Elem()))
		case *types.Chan:
			return fmt.Sprintf("chan(%d) %s", t.Dir(), key(t.Elem()))
		case *types.Map:
			return "map[" + key(t.Key()) + "]" + key(t.Elem())
		case *types.Signature:
			return fmt.Sprintf("func(%s) (%s) %t", key(t.Params()), key(t.Results()), t.Variadic())
		case *types.Tuple:
			var keys []string
			for v := range t.Variables() {
				keys = append(keys, key(v.Type()))
			}
			return strings.Join(keys, ", ")
		case *types.Struct:
			var fields []string
			for i := range t.NumFields() {
				f := t.Field(i)
				name := f.Name()
				if !f.Exported() {
					name = d.qualifier(f.Pkg()) + "." + name
				}
				if _, ok := types.Unalias(f.Type()).(*types.Named); ok && f.Embedded() && !f.Exported() {
					// As in corrFieldNames, the type may have been renamed.
					name = ""
				}
				fields = append(fields, fmt.Sprintf("%s %t %s %q", name, f.Embedded(), key(f.Type()), t.Tag(i)))
			}
			return "struct{" + strings.Join(fields, "; ") + "}"
		case *types.Interface:
			// An interface in a term is not a constraint, so its methods
			// are its type set.
			if i := slices.Index(ifaces, t); i >= 0 {
				return fmt.Sprintf("$iface%d", i)
			}
			ifaces = append(ifaces, t)
			var methods []string
			for _, m := range d.sortedMethods(t) {
				methods = append(methods, d.methodID(m)+" "+key(m.Type()))
			}
			ifaces = ifaces[:len(ifaces)-1]
			return "interface{" + strings.Join(methods, "; ") + "}"
		case *types.Named:
			name := func(obj *types.TypeName) string {
				if obj.Pkg() == d.new {
					return "<new>." + obj.Name()
				}
				return d.qualifier(obj.Pkg()) + "." + obj.Name()
			}
			obj, targs := t.Obj(), t.TypeArgs()
			var k string
			switch obj.Pkg() {
			case d.old:
				switch c := d.counterpart(t.Origin()).(type) {
				case *types.Basic:
					return key(c)
				case *types.Named:
					k = name(c.Obj())
					if c.TypeArgs().Len() > 0 {
						targs = c.TypeArgs() // t is not generic
					}
				default:
					k = "<old>." + obj.Name()
				}
			case d.new:
				k = name(obj)
				if !obj.Exported() {
					d.newTermTypes[t.Origin()] = true
				}
			default:
				k = name(obj)
			}
			var args []string
			for arg := range targs.Types() {
				args = append(args, key(arg))
			}
			if len(args) > 0 {
				k += "[" + strings.Join(args, ", ") + "]"
			}
			return k
		case *types.TypeParam:
			if target := env.get(t); target != nil {
				t = target
			}
			return fmt.Sprintf("$%p", t)
		default:
			return types.TypeString(t, d.qualifier)
		}
	}
	return key(t)
}

// counterpart returns the type of the new package that the old named type t
// corresponds to, or nil if that is not known. An exported t can only
// correspond to the type that its name denotes in new, as in
// establishCorrespondence. An unexported t is known if it is in hints, or if
// its correspondence has been established.
func (d *differ) counterpart(t *types.Named) types.Type {
	if !t.Obj().Exported() {
		if c, ok := d.hints[t]; ok {
			return c
		}
		c := d.correspondMap.At(t)
		if c == nil {
			d.oldTermTypes[t] = true
			return nil
		}
		if _, ok := d.oldTermTypes[t]; !ok {
			d.oldTermTypes[t] = false
		}
		return c.(types.Type)
	}
	tn, ok := d.new.Scope().Lookup(t.Obj().Name()).(*types.TypeName)
	// establishCorrespondence never makes a named type correspond to a
	// generic alias.
	if !ok || isUninstantiatedGenericAlias(tn.Type()) {
		return nil
	}
	switch target := types.Unalias(tn.Type()).(type) {
	case *types.Named:
		if target.Obj().Pkg() != d.new {
			return nil
		}
		if isInstantiated(target) && t.TypeParams().Len() > 0 {
			return target.Origin()
		}
		return target
	case *types.Basic:
		return target
	}
	return nil
}

// checkHinted establishes the correspondences in hints that are not
// established yet, so that the types are checked (see nextHints). It records
// them all before checking any, so that checking one cannot make the old type
// of another correspond to a different new type. One whose check fails is
// kept, as typeKey assumed it, so that the order does not matter. (If the
// checks of two make a third old type correspond to two new types, the first
// wins, as elsewhere in apidiff.)
func (d *differ) checkHinted() {
	var olds []*types.Named
	for old := range d.hints {
		if d.correspondMap.At(old) == nil {
			olds = append(olds, old)
		}
	}
	slices.SortFunc(olds, func(x, y *types.Named) int { return strings.Compare(x.Obj().Name(), y.Obj().Name()) })
	for _, old := range olds {
		d.correspondMap.Set(old, d.hints[old])
	}
	for _, old := range olds {
		d.correspondMap.Delete(old)
		if !d.establishCorrespondence(old, d.hints[old], nil) {
			d.correspondMap.Set(old, d.hints[old])
		}
	}
}

// nextHints returns the hints for another run of checkCorrespondences, or nil
// if there is no need for one.
//
// Another run is needed if typeKey saw an unexported old type in a term
// before its correspondence was established, so that the term may have been
// matched wrongly. The next run also has the correspondences of the other
// old types that typeKey saw. Hints only grow, so the runs end. An old type
// whose counterpart is not known matches no new type, so the runs only find
// correspondences that the rest of the API forces, and they reach the same
// hints whatever the names and the order of the declarations. The fields of a
// generic type are compared only once its constraints match, so they cannot
// make a type in those constraints correspond.
//
// When no more are found, each unexported old type that typeKey saw and that
// still has no counterpart is paired with the new type of the same name, if
// typeKey also saw that. The next run matches terms with those pairs, and
// checkHinted checks them, so
//
//	type u struct{ X int }; type C interface{ u }
//
// to X string is reported as a change to u, not to C. Then the runs go on
// as before.
func (d *differ) nextHints() map[*types.Named]types.Type {
	hints := maps.Clone(d.hints)
	more := false
	for old, early := range d.oldTermTypes {
		if c := d.correspondMap.At(old); c != nil {
			hints[old] = c.(types.Type)
			more = more || early
		}
	}
	if more {
		return hints
	}
	for old := range d.oldTermTypes {
		if d.correspondMap.At(old) != nil {
			continue
		}
		tn, ok := d.new.Scope().Lookup(old.Obj().Name()).(*types.TypeName)
		if !ok || tn.IsAlias() {
			continue
		}
		if new, ok := tn.Type().(*types.Named); ok && d.newTermTypes[new] {
			hints[old] = new
			more = true
		}
	}
	if more {
		return hints
	}
	return nil
}

// qualifier qualifies the names of other packages by their path, and those of
// the universe by a string that is not a path.
func (d *differ) qualifier(pkg *types.Package) string {
	switch pkg {
	case nil:
		return "<universe>"
	case d.old, d.new:
		return ""
	}
	return pkg.Path()
}
