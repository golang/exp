// TODO: test exported alias refers to something in another package -- does correspondence work then?
// TODO: CODE COVERAGE
// TODO: note that we may miss correspondences because we bail early when we compare a signature (e.g. when lengths differ; we could do up to the shorter)
// TODO: if you add an unexported method to an exposed interface, you have to check that
//		every exposed type that previously implemented the interface still does. Otherwise
//		an external assignment of the exposed type to the interface type could fail.
// TODO: check constant values: large values aren't representable by some types.
// TODO: Document all the incompatibilities we don't check for.

package apidiff

import (
	"cmp"
	"fmt"
	"go/constant"
	"go/token"
	"go/types"
	"maps"
	"slices"
	"strings"

	"golang.org/x/tools/go/types/typeutil"
)

// Changes reports on the differences between the APIs of the old and new packages.
// It classifies each difference as either compatible or incompatible (breaking.) For
// a detailed discussion of what constitutes an incompatible change, see the README.
func Changes(old, new *types.Package) Report {
	return changesInternal(old, new, old.Path(), new.Path())
}

// changesInternal contains the core logic for comparing a single package, shared
// between Changes and ModuleChanges. The root package path arguments refer to the
// context of this apidiff invocation - when diffing a single package, they will be
// that package, but when diffing a whole module, they will be the root path of the
// module. This is used to give change messages appropriate context for object names.
// The old and new root must be tracked independently, since each side of the diff
// operation may be a different path.
func changesInternal(old, new *types.Package, oldRootPackagePath, newRootPackagePath string) Report {
	// Constraints can be compared before the correspondences of the
	// unexported types in their terms are known. If so, compare again,
	// knowing them (see differ.hints).
	var d *differ
	for hints := map[*types.Named]types.Type{}; hints != nil; hints = d.nextHints() {
		d = newDiffer(old, new, hints)
		d.checkCorrespondences()
	}
	d.checkAdded()
	d.checkSatisfaction(oldRootPackagePath)
	r := Report{}
	for _, m := range d.incompatibles.collect(oldRootPackagePath, newRootPackagePath) {
		r.Changes = append(r.Changes, Change{Message: m, Compatible: false})
	}
	for _, m := range d.compatibles.collect(oldRootPackagePath, newRootPackagePath) {
		r.Changes = append(r.Changes, Change{Message: m, Compatible: true})
	}
	return r
}

// ModuleChanges reports on the differences between the APIs of the old and new
// modules. It classifies each difference as either compatible or incompatible
// (breaking). This includes the addition and removal of entire packages. For a
// detailed discussion of what constitutes an incompatible change, see the README.
func ModuleChanges(old, new *Module) Report {
	var r Report

	oldPkgs := make(map[string]*types.Package)
	for _, p := range old.Packages {
		oldPkgs[old.relativePath(p)] = p
	}

	newPkgs := make(map[string]*types.Package)
	for _, p := range new.Packages {
		newPkgs[new.relativePath(p)] = p
	}

	for _, n := range slices.Sorted(maps.Keys(oldPkgs)) {
		op := oldPkgs[n]
		if np, ok := newPkgs[n]; ok {
			// shared package, compare surfaces
			rr := changesInternal(op, np, old.Path, new.Path)
			r.Changes = append(r.Changes, rr.Changes...)
		} else {
			// old package was removed
			r.Changes = append(r.Changes, packageChange(op, "removed", false))
		}
	}

	for _, n := range slices.Sorted(maps.Keys(newPkgs)) {
		np := newPkgs[n]
		if _, ok := oldPkgs[n]; !ok {
			// new package was added
			r.Changes = append(r.Changes, packageChange(np, "added", true))
		}
	}

	return r
}

func packageChange(p *types.Package, change string, compatible bool) Change {
	return Change{
		Message:    fmt.Sprintf("package %s: %s", p.Path(), change),
		Compatible: compatible,
	}
}

// Module is a convenience type for representing a Go module with a path and a
// slice of Packages contained within.
type Module struct {
	Path     string
	Packages []*types.Package
}

// relativePath computes the module-relative package path of the given Package.
func (m *Module) relativePath(p *types.Package) string {
	return strings.TrimPrefix(p.Path(), m.Path)
}

type differ struct {
	old, new *types.Package
	// Correspondences between named types.
	// The keys are *types.Named.
	// The values can be either named types or basic types.
	correspondMap typeutil.Map

	// The new types that unexported old types in the terms of constraints
	// correspond to, as far as earlier runs of checkCorrespondences found,
	// for matching those terms (see typeKey). Unexported types can
	// correspond to types with other names, so this cannot be known before
	// the rest of the API is compared.
	hints map[*types.Named]types.Type
	// The unexported old types that typeKey saw in terms and that are not in
	// hints. The value reports whether typeKey saw one before its
	// correspondence was known.
	oldTermTypes map[*types.Named]bool
	// The unexported new types that typeKey saw in terms.
	newTermTypes map[*types.Named]bool

	// Messages.
	incompatibles messageSet
	compatibles   messageSet
}

func newDiffer(old, new *types.Package, hints map[*types.Named]types.Type) *differ {
	return &differ{
		old:           old,
		new:           new,
		hints:         hints,
		oldTermTypes:  map[*types.Named]bool{},
		newTermTypes:  map[*types.Named]bool{},
		incompatibles: messageSet{},
		compatibles:   messageSet{},
	}
}

func (d *differ) incompatible(obj objectWithSide, part, format string, args ...any) {
	addMessage(d.incompatibles, obj, part, format, args)
}

func (d *differ) compatible(obj objectWithSide, part, format string, args ...any) {
	addMessage(d.compatibles, obj, part, format, args)
}

func addMessage(ms messageSet, obj objectWithSide, part, format string, args []any) {
	ms.add(obj, part, fmt.Sprintf(format, args...))
}

// checkCorrespondences compares the old and new objects of the same name,
// which establishes correspondences between their types.
func (d *differ) checkCorrespondences() {
	// Determine what has changed between old and new.

	isDefinedType := func(obj types.Object) bool {
		tn, ok := obj.(*types.TypeName)
		return ok && !tn.IsAlias()
	}

	// Pass 1: Check exported defined (non-alias) types first.
	// This records exact-name correspondences (e.g. old B <-> new B) in
	// correspondMap before aliases (e.g. old A = B) are unaliased in Pass 2.
	// See testdata/order.go.
	for _, name := range d.old.Scope().Names() {
		oldobj := d.old.Scope().Lookup(name)
		if !oldobj.Exported() || !isDefinedType(oldobj) {
			continue
		}
		newobj := d.new.Scope().Lookup(name)
		if newobj == nil {
			d.incompatible(objectWithSide{oldobj, false}, "", "removed")
			continue
		}
		d.checkObjects(oldobj, newobj)
	}

	// Pass 2: Check all remaining exported symbols (aliases, consts, vars, funcs).
	for _, name := range d.old.Scope().Names() {
		oldobj := d.old.Scope().Lookup(name)
		if !oldobj.Exported() || isDefinedType(oldobj) {
			continue
		}
		newobj := d.new.Scope().Lookup(name)
		if newobj == nil {
			d.incompatible(objectWithSide{oldobj, false}, "", "removed")
			continue
		}
		d.checkObjects(oldobj, newobj)
	}

	// Pass 3: Check the unexported types in hints that the rest of the API
	// does not make correspond.
	d.checkHinted()
}

// checkAdded reports the objects that were added in the new package.
func (d *differ) checkAdded() {
	for _, name := range d.new.Scope().Names() {
		newobj := d.new.Scope().Lookup(name)
		if newobj.Exported() && d.old.Scope().Lookup(name) == nil {
			d.compatible(objectWithSide{newobj, true}, "", "added")
		}
	}
}

// checkSatisfaction checks that every old type that implements an old
// interface still implements the corresponding new interface.
func (d *differ) checkSatisfaction(oldRootPackagePath string) {
	type correspondPair struct {
		old *types.Named
		new types.Type
	}
	var pairs []correspondPair
	d.correspondMap.Iterate(func(k types.Type, v any) {
		pairs = append(pairs, correspondPair{k.(*types.Named), v.(types.Type)})
	})
	slices.SortFunc(pairs, func(p1, p2 correspondPair) int {
		return cmp.Compare(types.TypeString(p1.old, nil), types.TypeString(p2.old, nil))
	})

	// Whole-package satisfaction.
	// For every old exposed interface oIface and its corresponding new interface nIface...
	for _, p1 := range pairs {
		otn1 := p1.old.Obj()
		nt1 := p1.new
		oIface, ok := otn1.Type().Underlying().(*types.Interface)
		if !ok {
			continue
		}
		nIface, ok := nt1.Underlying().(*types.Interface)
		if !ok {
			// If nt1 isn't an interface but otn1 is, then that's an incompatibility that
			// we've already noticed, so there's no need to do anything here.
			continue
		}
		// For every old type that implements oIface, its corresponding new type must implement
		// nIface.
		for _, p2 := range pairs {
			otn2 := p2.old.Obj()
			nt2 := p2.new
			if otn1 == otn2 {
				continue
			}
			if types.Implements(otn2.Type(), oIface) && !types.Implements(nt2, nIface) {
				// TODO(jba): the type name is not sufficient information here; we need the type args
				// if this is an instantiated generic type.
				d.incompatible(objectWithSide{otn2, false}, "", "no longer implements %s", objectString(otn1, oldRootPackagePath))
			}
		}
	}
}

func (d *differ) checkObjects(old, new types.Object) {
	switch old := old.(type) {
	case *types.Const:
		if new, ok := new.(*types.Const); ok {
			d.constChanges(old, new)
			return
		}
	case *types.Var:
		if new, ok := new.(*types.Var); ok {
			d.checkCorrespondence(objectWithSide{old, false}, "", old.Type(), new.Type(), nil)
			return
		}
	case *types.Func:
		switch new := new.(type) {
		case *types.Func:
			d.checkCorrespondence(objectWithSide{old, false}, "", old.Type(), new.Type(), nil)
			return
		case *types.Var:
			d.compatible(objectWithSide{old, false}, "", "changed from func to var")
			d.checkCorrespondence(objectWithSide{old, false}, "", old.Type(), new.Type(), nil)
			return

		}
	case *types.TypeName:
		if new, ok := new.(*types.TypeName); ok {
			d.checkCorrespondence(objectWithSide{old, false}, "", old.Type(), new.Type(), nil)
			return
		}
	default:
		panic("unexpected obj type")
	}
	// Here if kind of type changed.
	d.incompatible(objectWithSide{old, false}, "", "changed from %s to %s",
		objectKindString(old), objectKindString(new))
}

// Compare two constants.
func (d *differ) constChanges(old, new *types.Const) {
	ot := old.Type()
	nt := new.Type()
	// Check for change of type.
	if !d.correspond(ot, nt) {
		d.typeChanged(objectWithSide{old, false}, "", ot, nt)
		return
	}
	// Check for change of value.
	// We know the types are the same, so constant.Compare shouldn't panic.
	if !constant.Compare(old.Val(), token.EQL, new.Val()) {
		d.incompatible(objectWithSide{old, false}, "", "value changed from %s to %s", old.Val(), new.Val())
	}
}

func objectKindString(obj types.Object) string {
	switch obj.(type) {
	case *types.Const:
		return "const"
	case *types.Var:
		return "var"
	case *types.Func:
		return "func"
	case *types.TypeName:
		return "type"
	default:
		return "???"
	}
}

func (d *differ) checkCorrespondence(obj objectWithSide, part string, old, new types.Type, env *typeParamEnv) {
	switch d.compare(old, new, env) {
	case loosened:
		d.typeLoosened(obj, part, old, new)
	case breaksInference:
		// The signatures look the same: a named constraint changed.
		d.incompatible(obj, part, "changed constraint breaks type inference")
	case changed:
		d.typeChanged(obj, part, old, new)
	}
}

// compare is like corr, but for generic functions, methods and aliases it
// reports how the constraints of their type parameters changed, if nothing
// else did. Their types only appear at the top level of a declaration.
// (establishCorrespondence does the same for generic types.)
func (d *differ) compare(old, new types.Type, env *typeParamEnv) change {
	switch old := old.(type) {
	case *types.Signature:
		if new, ok := new.(*types.Signature); ok {
			return d.compareSignatures(old, new, nil, env)
		}
	case *types.Alias:
		if new, ok := new.(*types.Alias); ok && isUninstantiatedGenericAlias(old) && isUninstantiatedGenericAlias(new) {
			return d.compareGenericAliases(old, new, nil, env)
		}
	}
	if d.corr(old, new, nil, env) {
		return unchanged
	}
	return changed
}

func (d *differ) typeChanged(obj objectWithSide, part string, old, new types.Type) {
	olds, news := d.typeString(old, d.old), d.typeString(new, d.new)
	if olds == news && isUninstantiatedGenericAlias(old) {
		// Only the type parameters changed, so show them.
		olds = types.TypeString(old, types.RelativeTo(d.old))
		news = types.TypeString(new, types.RelativeTo(d.new))
	}
	d.incompatible(obj, part, "changed from %s to %s", olds, news)
}

// typeLoosened reports a compatible change from old to new that loosens constraints.
func (d *differ) typeLoosened(obj objectWithSide, part string, old, new types.Type) {
	olds, news := d.typeString(old, d.old), d.typeString(new, d.new)
	if isUninstantiatedGenericAlias(old) {
		// Only the type parameters changed, so show them.
		olds = types.TypeString(old, types.RelativeTo(d.old))
		news = types.TypeString(new, types.RelativeTo(d.new))
	}
	d.compatible(obj, part, "changed from %s to %s", olds, news)
}

func (d *differ) typeString(t types.Type, pkg *types.Package) string {
	return types.TypeString(removeNamesFromSignature(types.Unalias(t)), types.RelativeTo(pkg))
}

// removeNamesFromSignature returns a copy of t with parameter and result
// identifiers removed if t is a *types.Signature, or t unchanged otherwise.
//
// go/types always includes the argument and result names when formatting a signature.
// Since these can change without affecting compatibility, we don't want users to
// be distracted by them, so we remove them.
func removeNamesFromSignature(t types.Type) types.Type {
	sig, ok := t.(*types.Signature)
	if !ok {
		return t
	}

	dename := func(p *types.Tuple) *types.Tuple {
		var vars []*types.Var
		for v := range p.Variables() {
			vars = append(vars, types.NewVar(v.Pos(), v.Pkg(), "", v.Type()))
		}
		return types.NewTuple(vars...)
	}

	var tparams []*types.TypeParam
	for tp := range sig.TypeParams().TypeParams() {
		tparams = append(tparams, types.NewTypeParam(tp.Obj(), tp.Constraint()))
	}

	return types.NewSignatureType(nil, nil, tparams, dename(sig.Params()), dename(sig.Results()), sig.Variadic())
}
