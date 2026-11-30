package apidiff

import (
	"fmt"
	"go/types"
	"sort"
)

// Two types are correspond if they are identical except for defined types,
// which must correspond.
//
// Two defined types correspond if they can be interchanged in the old and new APIs,
// possibly after a renaming.
//
// This is not a pure function. If we come across named types while traversing,
// we establish correspondence.
func (d *differ) correspond(old, new types.Type) bool {
	return d.corr(old, new, nil, nil)
}

// corr determines whether old and new correspond. The argument p is a list of
// known interface identities, to avoid infinite recursion.
//
// corr calls itself recursively as much as possible, to establish more
// correspondences and so check more of the API. E.g. if the new function has more
// parameters than the old, compare all the old ones before returning false.
//
// Compare this to the implementation of go/types.Identical.
func (d *differ) corr(old, new types.Type, p *ifacePair, env *typeParamEnv) bool {
	if !isUninstantiatedGenericAlias(old) {
		old = types.Unalias(old)
	}
	if !isUninstantiatedGenericAlias(new) {
		new = types.Unalias(new)
	}
	// Structure copied from types.Identical.
	switch old := old.(type) {
	case *types.Basic:
		if new, ok := new.(*types.Basic); ok {
			return old.Kind() == new.Kind()
		}

	case *types.Array:
		if new, ok := new.(*types.Array); ok {
			return d.corr(old.Elem(), new.Elem(), p, env) && old.Len() == new.Len()
		}

	case *types.Slice:
		if new, ok := new.(*types.Slice); ok {
			return d.corr(old.Elem(), new.Elem(), p, env)
		}

	case *types.Map:
		if new, ok := new.(*types.Map); ok {
			return d.corr(old.Key(), new.Key(), p, env) && d.corr(old.Elem(), new.Elem(), p, env)
		}

	case *types.Chan:
		if new, ok := new.(*types.Chan); ok {
			return d.corr(old.Elem(), new.Elem(), p, env) && old.Dir() == new.Dir()
		}

	case *types.Pointer:
		if new, ok := new.(*types.Pointer); ok {
			return d.corr(old.Elem(), new.Elem(), p, env)
		}

	case *types.Signature:
		if new, ok := new.(*types.Signature); ok {
			return d.compareSignatures(old, new, p, env) == unchanged
		}

	case *types.Tuple:
		if new, ok := new.(*types.Tuple); ok {
			for i := 0; i < old.Len(); i++ {
				if i >= new.Len() || !d.corr(old.At(i).Type(), new.At(i).Type(), p, env) {
					return false
				}
			}
			return old.Len() == new.Len()
		}

	case *types.Struct:
		if new, ok := new.(*types.Struct); ok {
			for i := 0; i < old.NumFields(); i++ {
				if i >= new.NumFields() {
					return false
				}
				of := old.Field(i)
				nf := new.Field(i)
				if of.Anonymous() != nf.Anonymous() ||
					old.Tag(i) != new.Tag(i) ||
					!d.corr(of.Type(), nf.Type(), p, env) ||
					!d.corrFieldNames(of, nf, env) {
					return false
				}
			}
			return old.NumFields() == new.NumFields()
		}

	case *types.Interface:
		if new, ok := new.(*types.Interface); ok {
			// Deal with circularity. See the comment in types.Identical.
			q := &ifacePair{old, new, p}
			for p != nil {
				if p.identical(q) {
					return true // same pair was compared before
				}
				p = p.prev
			}
			oldms := d.sortedMethods(old)
			newms := d.sortedMethods(new)
			for i, om := range oldms {
				if i >= len(newms) {
					return false
				}
				nm := newms[i]
				if d.methodID(om) != d.methodID(nm) || !d.corr(om.Type(), nm.Type(), q, env) {
					return false
				}
			}
			return old.NumMethods() == new.NumMethods() &&
				compareTypeSets(d.typeSetOf(old, env), d.typeSetOf(new, env)) == unchanged
		}

	case *types.Alias:
		if new, ok := new.(*types.Alias); ok {
			return d.compareGenericAliases(old, new, p, env) == unchanged
		}

	case *types.Named:
		return d.establishCorrespondence(old, new, env)

	case *types.TypeParam:
		if new, ok := new.(*types.TypeParam); ok {
			return env.get(old) == new
		}

	default:
		panic(fmt.Sprintf("unknown type kind %T", old))
	}
	return false
}

// compareSignatures compares two signatures for corr. If they are the same
// apart from the constraints of their type parameters, it returns how those
// changed (see compareTypeParamLists). Otherwise it returns changed.
func (d *differ) compareSignatures(old, new *types.Signature, p *ifacePair, env *typeParamEnv) change {
	env, ok := env.extend(old.TypeParams(), new.TypeParams())
	if !ok {
		return changed
	}
	tp := d.compareTypeParamLists(old.TypeParams(), new.TypeParams(), env, typeArgsInferable)
	pe := d.corr(old.Params(), new.Params(), p, env)
	re := d.corr(old.Results(), new.Results(), p, env)
	if old.Variadic() != new.Variadic() || !pe || !re {
		return changed
	}
	return tp
}

// compareGenericAliases is like compareSignatures, for two uninstantiated
// generic aliases.
func (d *differ) compareGenericAliases(old, new *types.Alias, p *ifacePair, env *typeParamEnv) change {
	env, ok := env.extend(old.TypeParams(), new.TypeParams())
	if !ok {
		return changed
	}
	tp := d.compareTypeParamLists(old.TypeParams(), new.TypeParams(), env, typeArgsNotInferable)
	if !d.corr(types.Unalias(old), types.Unalias(new), p, env) {
		return changed
	}
	return tp
}

// Compare old and new field names. We are determining correspondence across packages,
// so just compare names, not packages. For an unexported, embedded field of named
// type (non-named embedded fields are possible with aliases), we check that the type
// names correspond. We check the types for correspondence before this is called, so
// we've established correspondence.
func (d *differ) corrFieldNames(of, nf *types.Var, env *typeParamEnv) bool {
	if of.Anonymous() && nf.Anonymous() && !of.Exported() && !nf.Exported() {
		if on, ok := of.Type().(*types.Named); ok {
			nn := nf.Type().(*types.Named)
			return d.establishCorrespondence(on, nn, env)
		}
	}
	return of.Name() == nf.Name()
}

// establishCorrespondence records and validates a correspondence between
// old and new.
//
// If this is the first type corresponding to old, it checks that the type
// declaration is compatible with old and records its correspondence.
// Otherwise, it checks that new is equivalent to the previously recorded
// type corresponding to old.
func (d *differ) establishCorrespondence(old *types.Named, new types.Type, env *typeParamEnv) bool {
	oldname := old.Obj()
	// If there already is a corresponding new type for old, check that they
	// are the same.
	if c := d.correspondMap.At(old); c != nil {
		return types.Identical(c.(types.Type), new)
	}
	if oldname.Pkg() == d.old && oldname.Exported() && !isInstantiated(old) {
		// An exported defined type in old can only correspond to a type in new
		// if old's name in new still refers to that new type (possibly via an alias).
		newobj := d.new.Scope().Lookup(oldname.Name())
		ntn, ok := newobj.(*types.TypeName)
		if !ok {
			return false
		}
		target := types.Unalias(ntn.Type())
		if targetNamed, ok := target.(*types.Named); ok && isInstantiated(targetNamed) && old.TypeParams().Len() > 0 {
			target = targetNamed.Origin()
		}
		if !types.Identical(new, target) {
			return false
		}
	}

	// Attempt to establish a correspondence.
	// Assume the types don't correspond unless they have the same
	// ID, or are from the old and new packages, respectively.
	//
	// This is too conservative. For instance,
	//    [old] type A = q.B; [new] type A q.C
	// could be OK if in package q, B is an alias for C.
	// Or, using p as the name of the current old/new packages:
	//    [old] type A = q.B; [new] type A int
	// could be OK if in q,
	//    [old] type B int; [new] type B = p.A
	// In this case, p.A and q.B name the same type in both old and new worlds.
	// Note that this case doesn't imply circular package imports: it's possible
	// that in the old world, p imports q, but in the new, q imports p.
	//
	// However, if we didn't do something here, then we'd incorrectly allow cases
	// like the first one above in which q.B is not an alias for q.C
	//
	// What we should do is check that the old type, in the new world's package
	// of the same path, doesn't correspond to something other than the new type.
	// That is a bit hard, because there is no easy way to find a new package
	// matching an old one.
	var tp change
	switch new := new.(type) {
	case *types.Named:
		newn := new
		oobj := old.Obj()
		nobj := newn.Obj()
		if oobj.Pkg() != d.old || nobj.Pkg() != d.new {
			// Compare the fully qualified names of the types.
			//
			// TODO(jba): when comparing modules, we should only look at the
			// paths relative to the module path, because the module paths may differ.
			// See cmd/gorelease/testdata/internalcompat.
			var opath, npath string
			if oobj.Pkg() != nil {
				opath = oobj.Pkg().Path()
			}
			if nobj.Pkg() != nil {
				npath = nobj.Pkg().Path()
			}
			return oobj.Name() == nobj.Name() && opath == npath
		}
		if isInstantiated(old) {
			// Two instantiated types correspond if their origins correspond and
			// their type argument lists correspond.
			// Do not record instantiated types in correspondMap or call
			// checkCompatibleDefined on them: their origins are checked below,
			// and checking an instantiated type's method set can cause unbounded
			// recursion when a generic method instantiates its receiver type
			// (go.dev/issue/83666).
			return isInstantiated(new) &&
				d.correspond(old.Origin(), new.Origin()) &&
				d.typeListsCorrespond(old.TypeArgs(), newn.TypeArgs(), env)
		}
		// Two generic named types correspond if their type parameter lists correspond.
		//
		// A constraint can refer to the type being declared, as in
		//	type T[P T[P]] interface{ M() P }
		// so checking the constraints can lead back here with the same types.
		// To avoid unbounded recursion, record the correspondence provisionally
		// before checking the constraints, and remove it if the check fails
		// (go.dev/issue/84053).
		d.correspondMap.Set(old, new)
		var ok bool
		env, ok = env.extend(old.TypeParams(), newn.TypeParams())
		if !ok {
			d.correspondMap.Delete(old)
			return false
		}
		tp = d.compareTypeParamLists(old.TypeParams(), newn.TypeParams(), env, typeArgsNotInferable)
		if tp == changed {
			d.correspondMap.Delete(old)
			return false
		}
	case *types.Basic:
		if old.Obj().Pkg() != d.old {
			// A named type from a package other than old never corresponds to a basic type.
			return false
		}
	default:
		// Only named and basic types can correspond.
		return false
	}
	// If there is no correspondence, create one.
	d.correspondMap.Set(old, new)
	if tp == loosened {
		d.typeLoosened(objectWithSide{oldname, false}, ", type parameters", old, new)
	}
	// Check that the corresponding types are compatible.
	d.checkCompatibleDefined(oldname, old, new, env)
	return true
}

func (d *differ) typeListsCorrespond(tl1, tl2 *types.TypeList, env *typeParamEnv) bool {
	if tl1.Len() != tl2.Len() {
		return false
	}
	for i := 0; i < tl1.Len(); i++ {
		if !d.corr(tl1.At(i), tl2.At(i), nil, env) {
			return false
		}
	}
	return true
}

// Two lists of type parameters correspond if they are the same length, and
// the constraints of corresponding type parameters correspond. The result is
// loosened if they correspond except that some new constraints are looser.
// If inferable is set, the type arguments of tps1 may be inferred, so a
// looser constraint must not break that (see compareConstraints).
func (d *differ) compareTypeParamLists(tps1, tps2 *types.TypeParamList, env *typeParamEnv, inferable bool) change {
	if tps1.Len() != tps2.Len() {
		return changed
	}
	var inferred *types.TypeParamList
	if inferable {
		inferred = tps1
	}
	c := unchanged
	for i := range tps1.Len() {
		c = max(c, d.compareConstraints(tps1.At(i), tps2.At(i), env, inferred))
		if c == changed {
			break
		}
	}
	return c
}

// Values for the inferable argument of compareTypeParamLists. Only the type
// arguments of functions and methods can be inferred.
const (
	typeArgsInferable    = true
	typeArgsNotInferable = false
)

func (d *differ) sortedMethods(iface *types.Interface) []*types.Func {
	ms := make([]*types.Func, iface.NumMethods())
	for i := 0; i < iface.NumMethods(); i++ {
		ms[i] = iface.Method(i)
	}
	sort.Slice(ms, func(i, j int) bool { return d.methodID(ms[i]) < d.methodID(ms[j]) })
	return ms
}

func (d *differ) methodID(m *types.Func) string {
	// If the method belongs to one of the two packages being compared, use
	// just its name even if it's unexported. That lets us treat unexported names
	// from the old and new packages as equal.
	if m.Pkg() == d.old || m.Pkg() == d.new {
		return m.Name()
	}
	return m.Id()
}

// Copied from the go/types package:

// An ifacePair is a node in a stack of interface type pairs compared for identity.
type ifacePair struct {
	x, y *types.Interface
	prev *ifacePair
}

func (p *ifacePair) identical(q *ifacePair) bool {
	return p.x == q.x && p.y == q.y || p.x == q.y && p.y == q.x
}

// isInstantiated reports whether t is instantiated from a generic type.
func isInstantiated(t *types.Named) bool {
	return t.Origin() != t
}

// isUninstantiatedGenericAlias reports whether t is a generic alias type that
// has not been instantiated.
func isUninstantiatedGenericAlias(t types.Type) bool {
	a, ok := t.(*types.Alias)
	return ok && a.TypeParams().Len() > 0 && a.TypeArgs().Len() == 0
}

// A typeParamEnv is a mapping from old type parameters
// to their corresponding new type parameters.
type typeParamEnv struct {
	m    map[*types.TypeParam]*types.TypeParam // old tparam -> new tparam
	next *typeParamEnv
}

// extend returns a new typeParamEnv based on e that maps each type parameter
// in tps1 to the corresponding type parameter in tps2.
// It returns (nil, false) if tps1 and tps2 have different lengths.
// If both lists are empty, it returns (e, true).
func (e *typeParamEnv) extend(tps1, tps2 *types.TypeParamList) (*typeParamEnv, bool) {
	if tps1.Len() != tps2.Len() {
		return nil, false
	}
	if tps1.Len() == 0 {
		return e, true
	}
	m := make(map[*types.TypeParam]*types.TypeParam, tps1.Len())
	for i := range tps1.Len() {
		m[tps1.At(i)] = tps2.At(i)
	}
	return &typeParamEnv{
		m:    m,
		next: e,
	}, true
}

// get returns the type parameter mapped to tp in e, or nil if none.
func (e *typeParamEnv) get(tp *types.TypeParam) *types.TypeParam {
	for ; e != nil; e = e.next {
		if target, ok := e.m[tp]; ok {
			return target
		}
	}
	return nil
}
