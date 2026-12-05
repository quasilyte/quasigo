package testutil

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/quasilyte/quasigo"
	"github.com/quasilyte/quasigo/internal/evaltest"
	"github.com/quasilyte/quasigo/internal/ir"
	"github.com/quasilyte/quasigo/internal/qruntime"
	"github.com/quasilyte/quasigo/qnative"
	"github.com/quasilyte/quasigo/stdlib/qfmt"
	"github.com/quasilyte/quasigo/stdlib/qstrconv"
	"github.com/quasilyte/quasigo/stdlib/qstrings"
)

type Runner struct {
	root *testing.T

	workdir string

	Targets []RunnerTarget

	NewEnv func() *quasigo.Env
}

type RunnerTarget struct {
	Prefix string
	Name   string
	Path   string
}

func NewRunner(t *testing.T) *Runner {
	return &Runner{root: t}
}

func (r *Runner) Run() {
	{
		workdir, err := os.Getwd()
		if err != nil {
			r.root.Fatalf("getwd: %v", err)
		}
		r.workdir = workdir
	}

	if len(r.Targets) == 0 {
		r.Targets = r.testdataTargets()
		if len(r.Targets) == 0 {
			r.root.Fatalf("no targets provided and testdata is empty")
		}
	}

	for _, target := range r.Targets {
		testName := target.Name
		if target.Prefix != "" {
			testName = target.Prefix + "/" + target.Name
		}
		r.root.Run(testName, func(t *testing.T) {
			r.runTarget(t, target)
		})
	}
}

func (r *Runner) testdataTargets() []RunnerTarget {
	return r.collectTargets("", filepath.Join(r.workdir, "testdata"))
}

func (r *Runner) collectTargets(prefix, p string) []RunnerTarget {
	files, err := os.ReadDir(p)
	if err != nil {
		r.root.Fatalf("find %q targets: %v", p, err)
	}

	targets := make([]RunnerTarget, 0, len(files))
	for _, d := range files {
		if !d.IsDir() {
			continue
		}
		absPath := filepath.Join(p, d.Name())
		if strings.HasSuffix(d.Name(), "_list") {
			newPrefix := d.Name()
			if prefix != "" {
				newPrefix = prefix + "/" + d.Name()
			}
			targets = append(targets, r.collectTargets(newPrefix, absPath)...)
			continue
		}
		targets = append(targets, RunnerTarget{
			Prefix: prefix,
			Name:   d.Name(),
			Path:   absPath,
		})
	}
	return targets
}

func (r *Runner) runTarget(t *testing.T, target RunnerTarget) {
	fset := token.NewFileSet()
	pkgName, pkgFiles, err := parsePackageDir(fset, target.Path)
	if err != nil {
		t.Fatalf("parse %s dir: %v", target.Name, err)
	}
	typesConfig := &types.Config{Importer: &fallbackImporter{
		// The default importer can't find module-local packages (like evaltest).
		primary:  importer.Default(),
		fallback: importer.ForCompiler(fset, "source", nil),
	}}
	typesInfo := &types.Info{
		Types:     make(map[ast.Expr]types.TypeAndValue),
		Uses:      make(map[*ast.Ident]types.Object),
		Defs:      make(map[*ast.Ident]types.Object),
		Instances: make(map[*ast.Ident]types.Instance),
	}
	typesPkg, err := typesConfig.Check(pkgName, fset, pkgFiles, typesInfo)
	if err != nil {
		t.Fatalf("typecheck %s: %v", target.Name, err)
	}

	testPackage := &testPackage{
		typesPackage: typesPkg,
		typesInfo:    typesInfo,
		fset:         fset,
		files:        make([]*testFile, len(pkgFiles)),
	}
	for i := range pkgFiles {
		f := r.newTestFile(t, fset, pkgFiles[i])
		f.pkg = testPackage
		testPackage.files[i] = f
	}

	// Run Go only once.
	// This output will be used for both normal and optimized quasigo runs.
	var goResult string
	if typesPkg.Path() == "main" {
		relpath, err := filepath.Rel(r.workdir, target.Path)
		if err != nil {
			t.Fatalf("get relpath: %v", err)
		}
		goResult = r.runGo(t, "./"+relpath)
	}

	r.runTest(t, testPackage, goResult, false)
	r.runTest(t, testPackage, goResult, true)
}

func (r *Runner) runTest(t *testing.T, pkg *testPackage, goResult string, optimize bool) {
	env := r.newTestEnv()

	compileContext := &quasigo.CompileContext{
		Env:      env.handle,
		Package:  pkg.typesPackage,
		Types:    pkg.typesInfo,
		Sizes:    types.SizesFor("gc", runtime.GOARCH),
		Fset:     pkg.fset,
		Optimize: optimize,
		Static:   true,
	}
	checkDisasm := false
	checkIR := false
	checkConstants := false
	for _, f := range pkg.files {
		if len(f.GetConstantsChecks(optimize)) != 0 {
			checkConstants = true
		}
		if len(f.GetIRDumpChecks(optimize)) != 0 {
			checkIR = true
		}
		if len(f.GetDisasmChecks(optimize)) != 0 {
			checkDisasm = true
		}
	}
	var irdumpResults map[string]string
	var irSnapshots []*ir.Func
	if checkIR {
		compileContext.TestingContext = &compilerTestingContext{
			OnFuncIR: func(fn *ir.Func) {
				irSnapshots = append(irSnapshots, cloneIRFunc(fn))
			},
		}
	}
	r.compileQuasigo(t, compileContext, pkg)
	if checkIR {
		// IR is dumped after the unit is compiled: a func can call
		// the funcs that are not bound to the env at the time of its compilation.
		irdumpResults = make(map[string]string, len(irSnapshots))
		for _, fn := range irSnapshots {
			irdumpResults[fn.Name] = ir.Dump(fn)
		}
	}

	suffix := ""
	if optimize {
		suffix = "_opt"
	}

	if checkIR {
		t.Run("irdump", func(t *testing.T) {
			for _, f := range pkg.files {
				r.checkIR(t, f, irdumpResults, f.GetIRDumpChecks(optimize))
			}
		})
	}

	if checkDisasm {
		t.Run("disasm"+suffix, func(t *testing.T) {
			for _, f := range pkg.files {
				r.checkDisasm(t, f, env, f.GetDisasmChecks(optimize))
			}
		})
	}

	if checkConstants {
		t.Run("constants"+suffix, func(t *testing.T) {
			for _, f := range pkg.files {
				r.checkConstants(t, f, env, f.GetConstantsChecks(optimize))
			}
		})
	}

	if pkg.typesPackage.Path() == "main" {
		t.Run("exec"+suffix, func(t *testing.T) {
			quasigoResult := r.runQuasigo(t, env)
			if diff := cmp.Diff(quasigoResult, goResult); diff != "" {
				t.Fatalf("output mismatch (-have +want):\n%s", diff)
			}
		})
	}
}

func (r *Runner) checkIR(t *testing.T, f *testFile, irdump map[string]string, checks []disasmCheck) {
	for _, c := range checks {
		funcKey := qruntime.FuncKey{
			Qualifier: f.pkg.typesPackage.Path(),
			Name:      c.funcName,
		}
		dump, ok := irdump[funcKey.String()]
		if !ok {
			t.Fatalf("can't find IR dump for %s", funcKey)
		}
		have := splitLines(dump)
		want := splitLines(c.expected)
		if diff := cmp.Diff(have, want); diff != "" {
			t.Errorf("%s:%d: irdump mismatch (-have +want):\n%s", f.name, c.line, diff)
			fmt.Println("For copy/paste:")
			for _, l := range strings.Split(dump, "\n") {
				if l == "" {
					continue
				}
				fmt.Printf("// %s\n", l)
			}
			t.FailNow()
		}
	}
}

func (r *Runner) checkConstants(t *testing.T, f *testFile, env *testEnv, checks []disasmCheck) {
	for _, c := range checks {
		fn := env.handle.GetFunc(f.pkg.typesPackage.Path(), c.funcName)

		var buf strings.Builder
		buf.WriteString("  scalar constants: [")
		for i, v := range fn.ScalarConstants() {
			if i != 0 {
				buf.WriteByte(' ')
			}
			buf.WriteString(strconv.FormatInt(int64(v), 10))
		}
		buf.WriteString("]\n")
		buf.WriteString("  string constants: [")
		for i, v := range fn.StringConstants() {
			if i != 0 {
				buf.WriteByte(' ')
			}
			buf.WriteByte('"')
			buf.WriteString(v)
			buf.WriteByte('"')
		}
		buf.WriteString("]\n")

		have := splitLines(buf.String())
		want := splitLines(c.expected)
		if diff := cmp.Diff(have, want); diff != "" {
			t.Errorf("%s:%d: constants mismatch (-have +want):\n%s", f.name, c.line, diff)
			fmt.Println("For copy/paste:")
			for _, l := range strings.Split(buf.String(), "\n") {
				if l == "" {
					continue
				}
				fmt.Printf("// %s\n", l)
			}
			t.FailNow()
		}
	}
}

func (r *Runner) checkDisasm(t *testing.T, f *testFile, env *testEnv, checks []disasmCheck) {
	for _, c := range checks {
		fn := env.handle.GetFunc(f.pkg.typesPackage.Path(), c.funcName)
		disasmOutput := quasigo.Disasm(env.handle, fn)
		have := splitLines(disasmOutput)
		want := splitLines(c.expected)
		if diff := cmp.Diff(have, want); diff != "" {
			t.Errorf("%s:%d: disasm mismatch (-have +want):\n%s", f.name, c.line, diff)
			fmt.Println("For copy/paste:")
			for _, l := range strings.Split(disasmOutput, "\n") {
				if l == "" {
					continue
				}
				fmt.Printf("// %s\n", l)
			}
			t.FailNow()
		}
	}
}

// compileQuasigo compiles all package files as one unit,
// so the test funcs can call each other in any order.
func (r *Runner) compileQuasigo(t *testing.T, ctx *quasigo.CompileContext, pkg *testPackage) {
	var unit quasigo.CompilationUnit
	for _, f := range pkg.files {
		for _, decl := range f.syntax.Decls {
			decl, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			if decl.Body == nil || decl.Type.TypeParams != nil {
				continue // Native func stubs
			}
			unit.Funcs = append(unit.Funcs, decl)
		}
	}
	result, err := quasigo.CompileUnit(ctx, &unit)
	if err != nil {
		t.Fatalf("compile %s: %v", pkg.typesPackage.Path(), err)
	}
	for _, fn := range result.Funcs {
		ctx.Env.AddFunc(fn)
	}
}

func (r *Runner) newTestFile(t *testing.T, fset *token.FileSet, syntax *ast.File) *testFile {
	f := &testFile{
		name:   filepath.Base(fset.Position(syntax.Pos()).Filename),
		syntax: syntax,
	}

	for _, decl := range syntax.Decls {
		decl, ok := decl.(*ast.FuncDecl)
		if !ok {
			continue
		}
		if decl.Doc != nil {
			r.loadFuncComments(t, fset, f, decl.Name.Name, decl.Doc)
		}
	}

	return f
}

func (r *Runner) newTestEnv() *testEnv {
	var env *quasigo.Env
	if r.NewEnv != nil {
		env = r.NewEnv()
	} else {
		env = quasigo.NewEnv()
	}
	stdout := &bytes.Buffer{}
	{
		env.AddNativeFunc(`builtin`, `PrintString`, func(ctx qnative.CallContext) {
			fmt.Fprintln(stdout, ctx.StringArg(0))
		})
		env.AddNativeFunc(`builtin`, `PrintByte`, func(ctx qnative.CallContext) {
			fmt.Fprintln(stdout, ctx.ByteArg(0))
		})
		env.AddNativeFunc(`builtin`, `PrintInt`, func(ctx qnative.CallContext) {
			fmt.Fprintln(stdout, ctx.IntArg(0))
		})
		env.AddNativeFunc(`builtin`, `PrintFloat`, func(ctx qnative.CallContext) {
			fmt.Fprintln(stdout, string(formatFloat(ctx.FloatArg(0))))
		})
		env.AddNativeFunc(`builtin`, `PrintBool`, func(ctx qnative.CallContext) {
			fmt.Fprintln(stdout, ctx.BoolArg(0))
		})
	}

	env.AddNativeMethod(`error`, `Error`, func(ctx qnative.CallContext) {
		err := ctx.InterfaceArg(0).(error)
		ctx.SetStringResult(err.Error())
	})

	qstrings.ImportAll(env)
	qstrconv.ImportAll(env)
	qfmt.ImportAll(env)
	importEvalTest(env)

	return &testEnv{
		handle: env,
		stdout: stdout,
	}
}

func (r *Runner) loadFuncComments(t *testing.T, fset *token.FileSet, f *testFile, funcName string, cg *ast.CommentGroup) {
	var disasmBoth strings.Builder
	var disasmBothLine int
	var disasm strings.Builder
	var disasmLine int
	var disasmOpt strings.Builder
	var disasmOptLine int
	var irdump strings.Builder
	var irdumpLine int
	var constants strings.Builder
	var constantsLine int
	var constantsOpt strings.Builder
	var constantsOptLine int

	var currentSection *strings.Builder
	for _, c := range cg.List {
		if !strings.HasPrefix(c.Text, "//") {
			continue
		}
		s := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
		switch {
		case strings.HasPrefix(s, "test:constants_opt"):
			currentSection = &constantsOpt
			constantsOptLine = fset.Position(c.Pos()).Line
			continue
		case strings.HasPrefix(s, "test:constants"):
			currentSection = &constants
			constantsLine = fset.Position(c.Pos()).Line
			continue
		case strings.HasPrefix(s, "test:irdump"):
			currentSection = &irdump
			irdumpLine = fset.Position(c.Pos()).Line
			continue
		case strings.HasPrefix(s, "test:disasm_opt"):
			currentSection = &disasmOpt
			disasmOptLine = fset.Position(c.Pos()).Line
			continue
		case strings.HasPrefix(s, "test:disasm_both"):
			currentSection = &disasmBoth
			disasmBothLine = fset.Position(c.Pos()).Line
			continue
		case strings.HasPrefix(s, "test:disasm"):
			currentSection = &disasm
			disasmLine = fset.Position(c.Pos()).Line
			continue
		case s == "":
			currentSection = nil
			continue
		}
		if currentSection == nil {
			continue
		}
		currentSection.WriteString(s)
		currentSection.WriteByte('\n')
	}

	if disasmBoth.Len() != 0 {
		if disasmOpt.Len() != 0 || disasm.Len() != 0 {
			t.Fatalf("used disasm_both with other disasm test directive")
		}
		disasm.WriteString(disasmBoth.String())
		disasmLine = disasmBothLine
		disasmOpt.WriteString(disasmBoth.String())
		disasmOptLine = disasmBothLine
	}
	if disasm.Len() != 0 {
		f.disasm = append(f.disasm, disasmCheck{
			line:     disasmLine,
			funcName: funcName,
			expected: disasm.String(),
		})
	}
	if disasmOpt.Len() != 0 {
		f.disasmOpt = append(f.disasmOpt, disasmCheck{
			line:     disasmOptLine,
			funcName: funcName,
			expected: disasmOpt.String(),
		})
	}
	if irdump.Len() != 0 {
		f.irdump = append(f.irdump, disasmCheck{
			line:     irdumpLine,
			funcName: funcName,
			expected: irdump.String(),
		})
	}
	if constants.Len() != 0 {
		f.constants = append(f.constants, disasmCheck{
			line:     constantsLine,
			funcName: funcName,
			expected: constants.String(),
		})
	}
	if constantsOpt.Len() != 0 {
		f.constantsOpt = append(f.constantsOpt, disasmCheck{
			line:     constantsOptLine,
			funcName: funcName,
			expected: constantsOpt.String(),
		})
	}
}

func (r *Runner) runGo(t *testing.T, main string) string {
	out, err := exec.Command("go", "run", main).CombinedOutput()
	if err != nil {
		t.Fatalf("run go: %v: %s", err, out)
	}
	return string(out)
}

func (r *Runner) runQuasigo(t *testing.T, env *testEnv) string {
	env.stdout.Reset()
	mainFunc := env.handle.GetFunc("main", "main")
	if mainFunc.IsNil() {
		t.Fatalf("can't find main function")
	}
	evalEnv := env.handle.GetEvalEnv(4096)
	quasigo.Call(evalEnv, mainFunc)
	return env.stdout.String()
}

func splitLines(s string) []string {
	lines := strings.Split(s, "\n")
	if len(lines) == 0 {
		return lines
	}
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	return lines
}

type testEnv struct {
	handle *quasigo.Env
	stdout *bytes.Buffer
}

type testPackage struct {
	typesInfo    *types.Info
	typesPackage *types.Package
	fset         *token.FileSet
	files        []*testFile
}

type testFile struct {
	name         string
	syntax       *ast.File
	disasm       []disasmCheck
	disasmOpt    []disasmCheck
	irdump       []disasmCheck
	constants    []disasmCheck
	constantsOpt []disasmCheck
	pkg          *testPackage
}

func (f *testFile) GetDisasmChecks(optimize bool) []disasmCheck {
	if optimize {
		return f.disasmOpt
	}
	return f.disasm
}

func (f *testFile) GetIRDumpChecks(optimize bool) []disasmCheck {
	if optimize {
		return f.irdump
	}
	return nil
}

func (f *testFile) GetConstantsChecks(optimize bool) []disasmCheck {
	if optimize {
		return f.constantsOpt
	}
	return f.constants
}

type disasmCheck struct {
	line     int
	funcName string
	expected string
}

type compilerTestingContext struct {
	OnFuncIR func(*ir.Func)
}

func (ctx *compilerTestingContext) FuncIR(fn *ir.Func) {
	ctx.OnFuncIR(fn)
}

// cloneIRFunc makes a copy of fn that is not affected by the further optimizations.
func cloneIRFunc(fn *ir.Func) *ir.Func {
	clone := *fn
	clone.Blocks = make([]ir.Block, len(fn.Blocks))
	for i, b := range fn.Blocks {
		b.Code = append([]ir.Inst(nil), b.Code...)
		clone.Blocks[i] = b
	}
	return &clone
}

// formatFloat formats a float value in builtin println() style.
func formatFloat(v float64) []byte {
	return strconv.AppendFloat(nil, v, 'g', -1, 64)
}

func importEvalTest(env *quasigo.Env) {
	const pkgPath = `github.com/quasilyte/quasigo/internal/evaltest`
	const pointType = `*` + pkgPath + `.Point`

	env.AddNativeFunc(pkgPath, `NewPoint`, func(ctx qnative.CallContext) {
		ctx.SetPtrResult(evaltest.NewPoint(ctx.IntArg(0), ctx.IntArg(1)))
	})
	env.AddNativeFunc(pkgPath, `NewPoints`, func(ctx qnative.CallContext) {
		ctx.SetSliceResult(evaltest.NewPoints(ctx.IntArg(0)))
	})
	env.AddNativeFunc(pkgPath, `NewStrings`, func(ctx qnative.CallContext) {
		ctx.SetSliceResult(evaltest.NewStrings())
	})
	env.AddNativeFunc(pkgPath, `SumX`, func(ctx qnative.CallContext) {
		ctx.SetIntResult(evaltest.SumX(ctx.SliceArg[*evaltest.Point](0)))
	})
	env.AddNativeFunc(pkgPath, `Digits`, func(ctx qnative.CallContext) {
		args := ctx.VariadicArg()
		xs := make([]int, len(args))
		for i, arg := range args {
			xs[i] = arg.(int)
		}
		ctx.SetIntResult(evaltest.Digits(xs...))
	})
	env.AddNativeFunc(pkgPath, `If[int]`, func(ctx qnative.CallContext) {
		ctx.SetIntResult(evaltest.If(ctx.BoolArg(0), ctx.IntArg(1), ctx.IntArg(2)))
	})
	env.AddNativeFunc(pkgPath, `If[bool]`, func(ctx qnative.CallContext) {
		ctx.SetBoolResult(evaltest.If(ctx.BoolArg(0), ctx.BoolArg(1), ctx.BoolArg(2)))
	})
	env.AddNativeFunc(pkgPath, `If[string]`, func(ctx qnative.CallContext) {
		ctx.SetStringResult(evaltest.If(ctx.BoolArg(0), ctx.StringArg(1), ctx.StringArg(2)))
	})
	env.AddNativeFunc(pkgPath, `If[[]byte]`, func(ctx qnative.CallContext) {
		ctx.SetSliceResult(evaltest.If(ctx.BoolArg(0), ctx.SliceArg[byte](1), ctx.SliceArg[byte](2)))
	})
	env.AddNativeFunc(pkgPath, `If[`+pointType+`]`, func(ctx qnative.CallContext) {
		ctx.SetPtrResult(evaltest.If(ctx.BoolArg(0), ctx.PtrArg[evaltest.Point](1), ctx.PtrArg[evaltest.Point](2)))
	})
	env.AddNativeFunc(pkgPath, `Len[`+pointType+`]`, func(ctx qnative.CallContext) {
		ctx.SetIntResult(evaltest.Len(ctx.SliceArg[*evaltest.Point](0)))
	})
	env.AddNativeFunc(pkgPath, `Describe[string,int]`, func(ctx qnative.CallContext) {
		ctx.SetStringResult(evaltest.Describe(ctx.StringArg(0), ctx.IntArg(1)))
	})
	env.AddNativeMethod(pointType, `X`, func(ctx qnative.CallContext) {
		ctx.SetIntResult(ctx.PtrArg[evaltest.Point](0).X)
	})
	env.AddNativeMethod(pointType, `Y`, func(ctx qnative.CallContext) {
		ctx.SetIntResult(ctx.PtrArg[evaltest.Point](0).Y)
	})
}

type fallbackImporter struct {
	primary  types.Importer
	fallback types.Importer
}

func (imp *fallbackImporter) Import(path string) (*types.Package, error) {
	pkg, err := imp.primary.Import(path)
	if err == nil {
		return pkg, nil
	}
	return imp.fallback.Import(path)
}

// parsePackageDir parses all Go files inside dir.
// All of these files should belong to the same package.
func parsePackageDir(fset *token.FileSet, dir string) (string, []*ast.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", nil, err
	}
	pkgName := ""
	var files []*ast.File
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, e.Name()), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return "", nil, err
		}
		if pkgName != "" && f.Name.Name != pkgName {
			return "", nil, fmt.Errorf("expected 1 package, found %s and %s", pkgName, f.Name.Name)
		}
		pkgName = f.Name.Name
		files = append(files, f)
	}
	if len(files) == 0 {
		return "", nil, fmt.Errorf("no Go files found")
	}
	return pkgName, files, nil
}
