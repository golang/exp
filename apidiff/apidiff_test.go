package apidiff

import (
	"bufio"
	"errors"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"go/version"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/packages/packagestest"
)

// The version to write into the go.mod file used to load the packages being tested.
const testGoVersion = "1.24"

func TestModuleChanges(t *testing.T) {
	packagestest.TestAll(t, testModuleChanges)
}

func testModuleChanges(t *testing.T, x packagestest.Exporter) {
	e := packagestest.Export(t, x, []packagestest.Module{
		{
			Name: "example.com/moda",
			Files: map[string]any{
				"foo/foo.go":     "package foo\n\nconst Version = 1",
				"foo/baz/baz.go": "package baz",
			},
		},
		{
			Name: "example.com/modb",
			Files: map[string]any{
				"foo/foo.go": "package foo\n\nconst Version = 2\nconst Other = 1",
				"bar/bar.go": "package bar",
			},
		},
	})
	defer e.Cleanup()

	a, err := loadModule(t, e.Config, "example.com/moda")
	if err != nil {
		t.Fatal(err)
	}
	b, err := loadModule(t, e.Config, "example.com/modb")
	if err != nil {
		t.Fatal(err)
	}
	report := ModuleChanges(a, b)
	if len(report.Changes) == 0 {
		t.Fatal("expected some changes, but got none")
	}
	wanti := []string{
		"./foo.Version: value changed from 1 to 2",
		"package example.com/moda/foo/baz: removed",
	}
	sort.Strings(wanti)

	got := report.messages(false)
	sort.Strings(got)

	if diff := cmp.Diff(wanti, got); diff != "" {
		t.Errorf("incompatibles: mismatch (-want, +got)\n%s", diff)
	}

	wantc := []string{
		"./foo.Other: added",
		"package example.com/modb/bar: added",
	}
	sort.Strings(wantc)

	got = report.messages(true)
	sort.Strings(got)

	if diff := cmp.Diff(wantc, got); diff != "" {
		t.Errorf("compatibles: mismatch (-want, +got)\n%s", diff)
	}
}

func TestChanges(t *testing.T) {
	testfiles, err := filepath.Glob(filepath.Join("testdata", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, testfile := range testfiles {
		name := strings.TrimSuffix(filepath.Base(testfile), ".go")
		t.Run(name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "go")
			wanti, wantc := splitIntoPackages(t, testfile, dir)
			sort.Strings(wanti)
			sort.Strings(wantc)

			oldpkg, err := loadPackage(t, "apidiff/old", dir)
			if err != nil {
				t.Fatal(err)
			}
			newpkg, err := loadPackage(t, "apidiff/new", dir)
			if err != nil {
				t.Fatal(err)
			}

			report := Changes(oldpkg.Types, newpkg.Types)

			got := report.messages(false)
			if diff := cmp.Diff(wanti, got); diff != "" {
				t.Errorf("incompatibles: mismatch (-want, +got)\n%s", diff)
			}
			got = report.messages(true)
			if diff := cmp.Diff(wantc, got); diff != "" {
				t.Errorf("compatibles: mismatch (-want, +got)\n%s", diff)
			}
		})
	}
}

func splitIntoPackages(t *testing.T, file, dir string) (incompatibles, compatibles []string) {
	// Read the input file line by line.
	// Write a line into the old or new package,
	// dependent on comments.
	// Also collect expected messages.
	f, err := os.Open(file)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	if err := os.MkdirAll(filepath.Join(dir, "src", "apidiff"), 0700); err != nil {
		t.Fatal(err)
	}
	goVer := testGoVersion
	if version.Compare(runtime.Version(), "go1.27") >= 0 {
		goVer = "1.27"
	}
	goMod := fmt.Sprintf("module apidiff\ngo %s\n", goVer)
	if err := os.WriteFile(filepath.Join(dir, "src", "apidiff", "go.mod"), []byte(goMod), 0600); err != nil {
		t.Fatal(err)
	}

	oldd := filepath.Join(dir, "src/apidiff/old")
	newd := filepath.Join(dir, "src/apidiff/new")
	if err := os.MkdirAll(oldd, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(newd, 0700); err != nil && !os.IsExist(err) {
		t.Fatal(err)
	}

	oldf, err := os.Create(filepath.Join(oldd, "old.go"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := oldf.Close(); err != nil {
			t.Fatal(err)
		}
	}()

	newf, err := os.Create(filepath.Join(newd, "new.go"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := newf.Close(); err != nil {
			t.Fatal(err)
		}
	}()

	wl := func(f *os.File, line string) {
		if _, err := fmt.Fprintln(f, line); err != nil {
			t.Fatal(err)
		}
	}
	writeBoth := func(line string) { wl(oldf, line); wl(newf, line) }
	writeln := writeBoth
	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()
		tl := strings.TrimSpace(line)
		switch {
		case tl == "// old":
			writeln = func(line string) { wl(oldf, line) }
		case tl == "// new":
			writeln = func(line string) { wl(newf, line) }
		case tl == "// both":
			writeln = writeBoth
		case strings.HasPrefix(tl, "// i "):
			incompatibles = append(incompatibles, strings.TrimSpace(tl[4:]))
		case strings.HasPrefix(tl, "// c "):
			compatibles = append(compatibles, strings.TrimSpace(tl[4:]))
		default:
			writeln(line)
		}
	}
	if s.Err() != nil {
		t.Fatal(s.Err())
	}
	return
}

// Copied from cmd/apidiff/main.go.
func loadModule(t *testing.T, cfg *packages.Config, modulePath string) (*Module, error) {
	needsGoPackages(t)

	cfg.Mode = cfg.Mode | packages.LoadTypes
	loaded, err := packages.Load(cfg, fmt.Sprintf("%s/...", modulePath))
	if err != nil {
		return nil, err
	}
	if len(loaded) == 0 {
		return nil, fmt.Errorf("found no packages for module %s", modulePath)
	}
	var tpkgs []*types.Package
	var errs []error
	for _, p := range loaded {
		if len(p.Errors) > 0 {
			for _, e := range p.Errors {
				errs = append(errs, e)
			}
			continue
		}
		tpkgs = append(tpkgs, p.Types)
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}

	return &Module{Path: modulePath, Packages: tpkgs}, nil
}

func loadPackage(t *testing.T, importPath, goPath string) (*packages.Package, error) {
	needsGoPackages(t)

	cfg := &packages.Config{
		Mode: packages.LoadTypes,
	}
	if goPath != "" {
		cfg.Env = append(os.Environ(), "GOPATH="+goPath)
		cfg.Dir = filepath.Join(goPath, "src", filepath.FromSlash(importPath))
	}
	pkgs, err := packages.Load(cfg, importPath)
	if err != nil {
		return nil, err
	}
	if len(pkgs[0].Errors) > 0 {
		if version.Compare(runtime.Version(), "go1.27") < 0 && hasGenericMethodSyntaxError(pkgs[0].Errors) {
			return loadPackageWithGenericMethods(importPath, cfg.Dir)
		}
		return nil, joinPackageErrors(pkgs[0].Errors)
	}
	return pkgs[0], nil
}

func hasGenericMethodSyntaxError(errs []packages.Error) bool {
	for _, e := range errs {
		if strings.Contains(e.Msg, "method must have no type parameters") {
			return true
		}
	}
	return false
}

// loadPackageWithGenericMethods parses and type-checks a package containing Go 1.27
// generic methods when running under Go 1.26, whose go/types already supports
// generic methods once TypeParams are attached to the method's ast.FuncDecl.
func loadPackageWithGenericMethods(importPath, dir string) (*packages.Package, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	var files []*ast.File
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		filename := filepath.Join(dir, entry.Name())
		src, err := os.ReadFile(filename)
		if err != nil {
			return nil, err
		}
		f1, _ := parser.ParseFile(fset, filename, src, parser.AllErrors)
		if f1 == nil {
			return nil, fmt.Errorf("failed to parse %s", filename)
		}
		srcNoRecv := append([]byte(nil), src...)
		base := fset.File(f1.Pos()).Base()
		for _, decl := range f1.Decls {
			if fdecl, ok := decl.(*ast.FuncDecl); ok && fdecl.Recv != nil {
				start := int(fdecl.Recv.Pos()) - base
				end := int(fdecl.Recv.End()) - base
				for i := start; i < end; i++ {
					if srcNoRecv[i] != '\n' {
						srcNoRecv[i] = ' '
					}
				}
			}
		}
		f2, err := parser.ParseFile(token.NewFileSet(), filename, srcNoRecv, 0)
		if err != nil {
			return nil, err
		}
		for i, decl := range f1.Decls {
			if fdecl, ok := decl.(*ast.FuncDecl); ok && fdecl.Recv != nil {
				fdecl.Type.TypeParams = f2.Decls[i].(*ast.FuncDecl).Type.TypeParams
			}
		}
		files = append(files, f1)
	}
	var typeErrs []error
	conf := types.Config{
		Importer: importer.Default(),
		Error: func(err error) {
			if strings.Contains(err.Error(), "methods cannot have type parameters") {
				return
			}
			typeErrs = append(typeErrs, err)
		},
	}
	tpkg, _ := conf.Check(importPath, fset, files, nil)
	if len(typeErrs) > 0 {
		return nil, errors.Join(typeErrs...)
	}
	return &packages.Package{Types: tpkg}, nil
}

func joinPackageErrors(errs []packages.Error) error {
	list := make([]error, len(errs))
	for i := range errs {
		list[i] = errs[i]
	}
	return errors.Join(list...)
}

func TestExportedFields(t *testing.T) {
	pkg, err := loadPackage(t, "golang.org/x/exp/apidiff/testdata/exported_fields", "")
	if err != nil {
		t.Fatal(err)
	}
	typeof := func(name string) types.Type {
		return pkg.Types.Scope().Lookup(name).Type()
	}

	s := typeof("S")
	su := s.(*types.Named).Underlying().(*types.Struct)

	ef := exportedSelectableFields(su)
	wants := []struct {
		name string
		typ  types.Type
	}{
		{"A1", typeof("A1")},
		{"D", types.Typ[types.Bool]},
		{"E", types.Typ[types.Int]},
		{"F", typeof("F")},
		{"S", types.NewPointer(s)},
	}

	if got, want := len(ef), len(wants); got != want {
		t.Errorf("got %d fields, want %d\n%+v", got, want, ef)
	}
	for _, w := range wants {
		if got := ef[w.name]; got != nil && !types.Identical(got.Type(), w.typ) {
			t.Errorf("%s: got %v, want %v", w.name, got.Type(), w.typ)
		}
	}
}

// TestRecursiveAnonymousInterface checks interfaces that contain themselves
// through an anonymous interface, in constraints and in a generic type.
// go/types accepts such interfaces but the compiler does not
// (go.dev/issue/56103), so the packages cannot be loaded like those in
// testdata.
func TestRecursiveAnonymousInterface(t *testing.T) {
	check := func(src string) *types.Package {
		t.Helper()
		src = `package p

type R interface {
	Self() interface{ R }
	Extra()
}

type R2 interface{ Extra() }

type A[T any] interface{ M() interface{ A[T] } }
` + src
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "p.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg, err := new(types.Config).Check("p", fset, []*ast.File{f}, nil)
		if err != nil {
			t.Fatal(err)
		}
		return pkg
	}
	oldpkg := check(`
func F[T R, E any](x T)           {}
func K[T ~[]interface{ R }](x T) {}
`)
	newpkg := check(`
func F[T R2, E any](x T)          {}
func K[T ~[]interface{ R }](x T) {}
`)
	report := Changes(oldpkg, newpkg)
	if got := report.messages(false); len(got) > 0 {
		t.Errorf("got incompatible changes %q, want none", got)
	}
	want := []string{"F: changed from func[T R, E any](T) to func[T R2, E any](T)"}
	if diff := cmp.Diff(want, report.messages(true)); diff != "" {
		t.Errorf("compatibles: mismatch (-want, +got)\n%s", diff)
	}
}

// TestTermTypeOrder checks that the reports on constraints with unexported
// types in their terms do not depend on the names or the order of the
// declarations. Most cases are also in testdata. Each case is compared with
// its declarations renamed so that they sort in other orders, and reordered.
func TestTermTypeOrder(t *testing.T) {
	for _, test := range []struct {
		name     string
		old, new []string // declarations, one per line
	}{
		{
			"G",
			[]string{"type ta int", "func Z(x ta) {}", "func G[T ta | string](x T) {}"},
			[]string{"type ta int", "type tc int", "func Z(x tc) {}", "func G[T ta | string](x T) {}"},
		},
		{
			"A1",
			[]string{"type ua int", "func Z1(x ua) {}", "func A1[T ua | string](x T) {}"},
			[]string{"type uc int", "func Z1(x uc) {}", "func A1[T uc | string](x T) {}"},
		},
		{
			"FS",
			[]string{"type a int", "func FS[T ~struct{ a }](x T) {}", "func Use(x a) {}"},
			[]string{"type b int", "type a = b", "func FS[T ~struct{ a }](x T) {}", "func Use(x b) {}"},
		},
		{
			"GW",
			[]string{
				"type tw int", "type w struct{ X int }",
				"type GW[T tw | string] struct{ F w }", "func KW[T w | int](x T) {}", "func ZW(x tw) {}",
			},
			[]string{
				"type tw int", "type tx int", "type w2 struct{ X string }",
				"type GW[T tw | string] struct{ F w2 }", "func KW[T w2 | int](x T) {}", "func ZW(x tx) {}",
			},
		},
		{
			"GW types",
			[]string{
				"type tw int", "type w struct{ X int }",
				"type GW[T tw | string] struct{ F w }", "type KW[T w | int] struct{}", "type ZW struct{ F tw }",
			},
			[]string{
				"type tw int", "type tx int", "type w2 struct{ X string }",
				"type GW[T tw | string] struct{ F w2 }", "type KW[T w2 | int] struct{}", "type ZW struct{ F tx }",
			},
		},
		{
			"AA",
			[]string{
				"type u1 int", "type u2 struct{ X int }",
				"type AA[T u2 | string] struct{}", "type BB[T u1 | string] struct{ F u2 }", "type Z struct{ F u1 }",
			},
			[]string{
				"type v1 int", "type u2 struct{ X string }", "type v2 struct{ X int }",
				"type AA[T u2 | string] struct{}", "type BB[T v1 | string] struct{ F v2 }", "type Z struct{ F v1 }",
			},
		},
		{
			"AA renamed",
			[]string{
				"type u1 int", "type u2 struct{ X int }",
				"type AA[T u2 | string] struct{}", "type BB[T u1 | string] struct{ F u2 }", "type Z struct{ F u1 }",
			},
			[]string{
				"type v1 int", "type v2 struct{ X int }",
				"type AA[T v2 | string] struct{}", "type BB[T v1 | string] struct{ F v2 }", "type Z struct{ F v1 }",
			},
		},
		{
			"AU",
			[]string{"type u struct{ X int }", "type AU interface{ u }", "func FU[T u | int](x T) {}"},
			[]string{"type u struct{ X string }", "type AU interface{ u }", "func FU[T u | int](x T) {}"},
		},
		{
			"GM",
			[]string{
				"type q int", "type m struct{ X int }",
				"type AM[T m | int] struct{}", "type GM[T q | string] struct{ F m }",
			},
			[]string{
				"type q int", "type m2 struct{ X int }",
				"type AM[T m2 | int] struct{}", "type GM[T q | string] struct{ F m2 }",
			},
		},
		{
			"rr",
			[]string{
				"type rr[T interface{ ~[]rr[T] | ~int }] struct{ v T }",
				"func FRR[T interface{ ~[]rr[T] | ~int }](x rr[T]) {}",
			},
			[]string{
				"type rr[T interface{ ~[]rr[T] }] struct{ v T }",
				"func FRR[T interface{ ~[]rr[T] }](x rr[T]) {}",
			},
		},
		// In the following cases, nothing makes the unexported types
		// correspond, so they are paired by name. Checking one pair must not
		// make the old type of another pair correspond to a different type.
		{
			"pair forces pair",
			[]string{"type a struct{ F b }", "type b int", "type I interface{ a | b }"},
			[]string{"type a struct{ F c }", "type b int", "type c struct{ X string }", "type I interface{ a | b }"},
		},
		{
			"chain",
			[]string{
				"type u0 struct{ X string }", "type u2 struct{ F u0 }", "type u3 struct{ F u2 }",
				"type E0 interface{ u3 | string }", "type E6[T u0 | string] struct{}",
			},
			[]string{
				"type u2 struct{ X string }", "type u1 struct{ F u2 }", "type u3 struct{ F u1 }",
				"type E0 interface{ u3 | string }", "type E6[T u2 | string] struct{}",
			},
		},
		{
			"swap",
			[]string{
				"type u0 struct{ X int }", "type u1 struct{ X string }", "type u2 struct{ F u0 }",
				"type E2 interface{ u0 | string }", "type E3[T ~[]u1 | ~map[string]u2] struct{}",
			},
			[]string{
				"type u1 struct{ X int }", "type u0 struct{ X string }", "type u2 struct{ F u1 }",
				"type E2 interface{ u1 | string }", "type E3[T ~[]u0 | ~map[string]u2] struct{}",
			},
		},
		{
			// g and its new counterpart do not correspond, because the
			// constraint changed, but the terms were matched as if they did.
			"pair fails",
			[]string{"type g[T int | string] struct{}", "type p struct{ F g[int] }", "type C interface{ p | g[int] }"},
			[]string{"type g[T int] struct{}", "type p struct{ F g[int] }", "type C interface{ p | g[int] }"},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			declRE := regexp.MustCompile(`^(?:type|func) (\w+)`)
			var names []string
			for _, decl := range slices.Concat(test.old, test.new) {
				if name := declRE.FindStringSubmatch(decl)[1]; !slices.Contains(names, name) {
					names = append(names, name)
				}
			}
			slices.Sort(names)
			want := termTypeOrderReport(t, test.old, test.new)
			// Each renaming gives the names ranks, and so a sort order.
			for i := range 2 * len(names) {
				rank := map[string]int{}
				for j, name := range names {
					r := (j + i/2) % len(names) // rotate
					if i%2 == 1 {
						r = len(names) - 1 - r // and reverse
					}
					rank[name] = r
				}
				old, new := slices.Clone(test.old), slices.Clone(test.new)
				if i%2 == 1 {
					slices.Reverse(old)
					slices.Reverse(new)
				}
				renamed := map[string]string{} // new name to old name
				nameRE := regexp.MustCompile(`\b(` + strings.Join(names, "|") + `)\b`)
				rename := func(name string) string {
					prefix := "x"
					if token.IsExported(name) {
						prefix = "X"
					}
					n := fmt.Sprintf("%s%c%s", prefix, 'a'+rank[name], name)
					renamed[n] = name
					return n
				}
				for j := range old {
					old[j] = nameRE.ReplaceAllStringFunc(old[j], rename)
				}
				for j := range new {
					new[j] = nameRE.ReplaceAllStringFunc(new[j], rename)
				}
				got := termTypeOrderReport(t, old, new)
				unnameRE := regexp.MustCompile(`\b(` + strings.Join(slices.Collect(maps.Keys(renamed)), "|") + `)\b`)
				for j := range got {
					got[j] = unnameRE.ReplaceAllStringFunc(got[j], func(n string) string { return renamed[n] })
				}
				slices.Sort(got)
				if diff := cmp.Diff(want, got); diff != "" {
					t.Errorf("renamed and reordered as\nold:\n%s\nnew:\n%s\nmismatch (-want, +got):\n%s",
						strings.Join(old, "\n"), strings.Join(new, "\n"), diff)
				}
			}
		})
	}
}

// termTypeOrderReport returns the sorted messages of the report on the old
// and new declarations, prefixed with "i " or "c ".
func termTypeOrderReport(t *testing.T, oldDecls, newDecls []string) []string {
	t.Helper()
	check := func(decls []string) *types.Package {
		t.Helper()
		src := "package p\n\n" + strings.Join(decls, "\n") + "\n"
		fset := token.NewFileSet()
		f, err := parser.ParseFile(fset, "p.go", src, 0)
		if err != nil {
			t.Fatal(err)
		}
		pkg, err := new(types.Config).Check("p", fset, []*ast.File{f}, nil)
		if err != nil {
			t.Fatalf("%v in\n%s", err, src)
		}
		return pkg
	}
	var msgs []string
	for _, c := range Changes(check(oldDecls), check(newDecls)).Changes {
		prefix := "i "
		if c.Compatible {
			prefix = "c "
		}
		msgs = append(msgs, prefix+c.Message)
	}
	slices.Sort(msgs)
	return msgs
}

// needsGoPackages skips t if the go/packages driver (or 'go' tool) implied by
// the current process environment is not present in the path.
//
// Copied and adapted from golang.org/x/tools/internal/testenv.
func needsGoPackages(t *testing.T) {
	t.Helper()

	tool := os.Getenv("GOPACKAGESDRIVER")
	switch tool {
	case "off":
		// "off" forces go/packages to use the go command.
		tool = "go"
	case "":
		if _, err := exec.LookPath("gopackagesdriver"); err == nil {
			tool = "gopackagesdriver"
		} else {
			tool = "go"
		}
	}

	needsTool(t, tool)
}

// needsTool skips t if the named tool is not present in the path.
//
// Copied and adapted from golang.org/x/tools/internal/testenv.
func needsTool(t *testing.T, tool string) {
	_, err := exec.LookPath(tool)
	if err == nil {
		return
	}

	t.Helper()
	if allowMissingTool(tool) {
		t.Skipf("skipping because %s tool not available: %v", tool, err)
	} else {
		t.Fatalf("%s tool not available: %v", tool, err)
	}
}

func allowMissingTool(tool string) bool {
	if runtime.GOOS == "android" {
		// Android builds generally run tests on a separate machine from the build,
		// so don't expect any external tools to be available.
		return true
	}

	if tool == "go" && os.Getenv("GO_BUILDER_NAME") == "illumos-amd64-joyent" {
		// Work around a misconfigured builder (see https://golang.org/issue/33950).
		return true
	}

	// If a developer is actively working on this test, we expect them to have all
	// of its dependencies installed. However, if it's just a dependency of some
	// other module (for example, being run via 'go test all'), we should be more
	// tolerant of unusual environments.
	return !packageMainIsDevel()
}

// packageMainIsDevel reports whether the module containing package main
// is a development version (if module information is available).
//
// Builds in GOPATH mode and builds that lack module information are assumed to
// be development versions.
var packageMainIsDevel = func() bool { return true }
