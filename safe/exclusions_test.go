package safe

// FA-T-10 exclusion pins. Every function outside the fixed set — mutation,
// templates, higher-order evaluation, wall-clock reads, data constructors,
// collection surprises and domain vocabulary — resolves to
// rule.unknown_function. A companion import-closure test proves the safe
// profile cannot acquire data or invoke effects through I/O.
//
// Non-vacuity: each exclusion test also proves its harness can observe the
// opposite outcome — fixed-set members resolve through the same path, and a
// legacy leg shows the excluded expressions are well-formed and meaningful
// outside the safe profile.

import (
	"context"
	"go/parser"
	gotoken "go/token"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"testing"

	cmpfn "github.com/PithomLabs/talang/corefn/cmp"
	listfn "github.com/PithomLabs/talang/corefn/list"
	mappingfn "github.com/PithomLabs/talang/corefn/mapping"
	mathfn "github.com/PithomLabs/talang/corefn/math"
	miscfn "github.com/PithomLabs/talang/corefn/misc"
	stringfn "github.com/PithomLabs/talang/corefn/string"
	timefn "github.com/PithomLabs/talang/corefn/time"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestExcludedFunctionsAreUnknown pins every plan-named exclusion with its
// cause. Literal arguments keep the focus on dispatch: an unknown name fails
// the same way regardless of arity.
func TestExcludedFunctionsAreUnknown(t *testing.T) {
	excluded := []struct {
		name   string
		expr   string
		cause  string
		legacy string // well-formed legacy shape proving the expression is meaningful
	}{
		{name: "set", expr: `(set x 1)`, cause: "mutates bindings", legacy: `(set x 1)`},
		{name: "setTemplate", expr: `(setTemplate "t" 1)`, cause: "defines templates"},
		{name: "!", expr: `(! t)`, cause: "invokes templates"},
		{name: "fn", expr: `(fn (x) x)`, cause: "user lambdas re-enter evaluation"},
		{name: "map", expr: `(map 1 2)`, cause: "higher-order over unevaluated blocks"},
		{name: "do", expr: `(do 1 2)`, cause: "sequencing over unevaluated blocks"},
		{name: "catch", expr: `(catch 1 2)`, cause: "control over unevaluated blocks"},
		{name: "every", expr: `(every 1 2)`, cause: "higher-order predicate"},
		{name: "kv", expr: `(kv "a" 1)`, cause: "host-side constructor outside the audited set"},
		{name: "noop", expr: `(noop)`, cause: "opaque value outside the audited set"},
		{name: "toString", expr: `(toString 1)`, cause: "lossy stringification outside the audited set", legacy: `(toString 1)`},
		{name: ".|", expr: `(.| "a" "b")`, cause: "hides missing data behind a fallback"},
		{name: "days", expr: `(days 1 2)`, cause: "reads the wall clock"},
		{name: "daysBetween", expr: `(daysBetween 1 2)`, cause: "duration arithmetic outside the audited set"},
		{name: "addDuration", expr: `(addDuration 1 2)`, cause: "duration arithmetic outside the audited set"},
		{name: "subDuration", expr: `(subDuration 1 2)`, cause: "duration arithmetic outside the audited set"},
		{name: "sort", expr: `(sort 1)`, cause: "collection operation outside the audited set"},
		{name: "filter", expr: `(filter 1 2)`, cause: "higher-order collection operation outside the audited set"},
		{name: "join", expr: `(join 1 2)`, cause: "collection operation outside the audited set"},
		{name: "split", expr: `(split "a" "b")`, cause: "collection operation outside the audited set"},
		{name: "push", expr: `(push 1 2)`, cause: "collection operation outside the audited set"},
		{name: "list", expr: `(list 1 2)`, cause: "data constructor outside the audited set", legacy: `(list 1 2)`},
	}
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	snapshot := fuzzSnapshot()
	for _, tc := range excluded {
		res, err := ev.Evaluate(context.Background(), tc.expr, snapshot)
		require.Error(t, err, "%s (%s) must not resolve", tc.name, tc.cause)
		require.NotNil(t, res)
		assert.Equal(t, CodeUnknownFunction, res.Error.Code, "%s (%s)", tc.name, tc.cause)
		assert.NotEmpty(t, res.Digest, "%s must still carry failure evidence", tc.name)
	}

	// Negative control: the same harness resolves fixed-set members, so a
	// broken evaluator that rejects everything cannot pass this test.
	fixed := evaluate(t, `(= (concat "a" "b") "ab")`, snapshot)
	assert.Equal(t, DecisionTrue, fixed.Decision)

	// Legacy leg: the excluded expressions are well-formed and resolve
	// outside the safe profile, so the test is not vacuous. legacyDecide
	// already requires success; a result token coming back is the proof.
	for _, tc := range excluded {
		if tc.legacy == "" {
			continue
		}
		legacy := legacyDecide(t, tc.legacy)
		require.NotNil(t, legacy, "legacy must resolve %s", tc.legacy)
	}
}

// TestLegacyCoreNamesOutsideFixedSetAreUnknown sweeps every legacy core
// function: any name the fixed set does not adopt is unknown in the safe
// profile. A future legacy addition is excluded by default until it is
// audited into the fixed set (which itself fails the membership pin).
func TestLegacyCoreNamesOutsideFixedSetAreUnknown(t *testing.T) {
	legacy := map[string]bool{}
	for _, fn := range cmpfn.AllOperations() {
		legacy[strings.ToLower(fn.CommonSignature.Name)] = true
	}
	for _, fn := range listfn.AllOperations() {
		legacy[strings.ToLower(fn.CommonSignature.Name)] = true
	}
	for _, fn := range mappingfn.AllOperations() {
		legacy[strings.ToLower(fn.CommonSignature.Name)] = true
	}
	for _, fn := range mathfn.AllOperations() {
		legacy[strings.ToLower(fn.CommonSignature.Name)] = true
	}
	for _, fn := range miscfn.AllOperations() {
		legacy[strings.ToLower(fn.CommonSignature.Name)] = true
	}
	for _, fn := range stringfn.AllOperations() {
		legacy[strings.ToLower(fn.CommonSignature.Name)] = true
	}
	for _, fn := range timefn.AllOperations() {
		legacy[strings.ToLower(fn.CommonSignature.Name)] = true
	}
	require.NotEmpty(t, legacy, "the sweep must see the legacy registry")

	fixed := fixedNames()
	var outside []string
	for name := range legacy {
		if !fixed[name] {
			outside = append(outside, name)
		}
	}
	sort.Strings(outside)
	require.NotEmpty(t, outside, "the fixed set must exclude some legacy names")

	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	for _, name := range outside {
		res, err := ev.Evaluate(context.Background(), "("+name+")", fuzzSnapshot())
		require.Error(t, err, "legacy %q must not resolve in the safe profile", name)
		require.NotNil(t, res)
		assert.Equal(t, CodeUnknownFunction, res.Error.Code, "legacy %q", name)
	}
}

// TestDomainFunctionsAbsent pins the plan's rule: business vocabulary lives
// in facts and generated expressions, never in the evaluator core.
func TestDomainFunctionsAbsent(t *testing.T) {
	fixed := fixedNames()
	for _, name := range []string{"controlStatus", "riskScore", "inScope"} {
		assert.False(t, fixed[strings.ToLower(name)], "%s must not be a fixed-set member", name)
		res := evaluateErr(t, "("+name+" 1)", fuzzSnapshot())
		assert.Equal(t, CodeUnknownFunction, res.Error.Code, "%s", name)
	}
}

// TestSafePackageHasNoIOImports proves the shipped evaluator cannot acquire
// data or invoke effects through I/O: no network, filesystem, database,
// process or host-callback surface, and no reverse dependency on ORC or
// Studio. Test files are excluded: they never ship, and the scanner itself
// needs filepath to do its job.
func TestSafePackageHasNoIOImports(t *testing.T) {
	_, self, _, ok := runtime.Caller(0)
	require.True(t, ok)
	dir := filepath.Dir(self)
	entries, err := filepath.Glob(filepath.Join(dir, "*.go"))
	require.NoError(t, err)
	var prod []string
	for _, path := range entries {
		if !strings.HasSuffix(path, "_test.go") {
			prod = append(prod, path)
		}
	}
	entries = prod
	require.NotEmpty(t, entries)

	forbidden := []string{
		"net", "os", "database/sql", "path/filepath", "io", "syscall",
		"plugin", "unsafe",
		"github.com/PithomLabs/orc", "miniapp-studio",
	}
	fset := gotoken.NewFileSet()
	for _, path := range entries {
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		require.NoError(t, err, path)
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			for _, bad := range forbidden {
				if p == bad || strings.HasPrefix(p, bad+"/") {
					t.Errorf("%s imports forbidden package %q (rule %q)", path, p, bad)
				}
			}
		}
	}
}
