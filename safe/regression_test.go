package safe

import (
	"testing"

	talang "github.com/PithomLabs/talang"
	"github.com/PithomLabs/talang/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// legacyDecide evaluates through the preserved legacy path.
func legacyDecide(t *testing.T, source string) *token.TaToken {
	t.Helper()
	interp := talang.MustNewInterpreter()
	result := talang.MustLex(source)
	require.NoError(t, interp.Evaluate(result))
	return result
}

// The safe profile deliberately diverges from legacy semantics where
// the legacy behavior is loose, silent or surprising. These pins keep
// each divergence visible: if either side changes, the test names it.

func TestDivergenceLooseEquality(t *testing.T) {
	legacy := legacyDecide(t, `(= 1 "1")`)
	assert.True(t, legacy.IsBool() && legacy.Bool, "legacy keeps loose equality")

	res := evaluateErr(t, `(= 1 "1")`, nil)
	assert.Equal(t, CodeType, res.Error.Code)
}

func TestDivergenceTruthyAnd(t *testing.T) {
	interp := talang.MustNewInterpreter()
	result := talang.MustLex(`(and 1 2)`)
	err := interp.Evaluate(result)
	require.Error(t, err, "legacy fails non-boolean and/or with a return-type error")
	assert.Contains(t, err.Error(), "Unexpected return type")

	res := evaluateErr(t, `(and 1 2)`, nil)
	assert.Equal(t, CodeType, res.Error.Code)
}

func TestDivergenceMissingBinding(t *testing.T) {
	interp := talang.MustNewInterpreter()
	result := talang.MustLex(`(. nowhere)`)
	require.Error(t, interp.Evaluate(result), "legacy keeps error-on-missing")

	res := evaluate(t, `(. nowhere)`, nil)
	assert.Equal(t, DecisionIndeterminate, res.Decision)
}

func TestDivergenceHeadOfEmpty(t *testing.T) {
	legacy := legacyDecide(t, `(head (list))`)
	assert.True(t, legacy.IsNull(), "legacy keeps null head of empty list")

	snapshot := token.NewMap(map[string]*token.TaToken{"empty": token.NewList()})
	res := evaluate(t, `(head (. empty))`, snapshot)
	assert.Equal(t, DecisionIndeterminate, res.Decision)
}

func TestDivergenceConcat(t *testing.T) {
	legacy := legacyDecide(t, `(concat "a" "b")`)
	assert.True(t, legacy.IsString() && legacy.String == "ab", "legacy concat joins strings")

	interp := talang.MustNewInterpreter()
	require.Error(t, interp.Evaluate(talang.MustLex(`(concat 1 2)`)), "legacy rejects numeric concat")

	res := evaluate(t, `(= (concat "a" "b") "ab")`, nil)
	assert.Equal(t, DecisionTrue, res.Decision)

	res = evaluateErr(t, `(concat 1 2)`, nil)
	assert.Equal(t, CodeType, res.Error.Code)
}

func TestAgreementOnCoreSemantics(t *testing.T) {
	// Where legacy behavior is already strict and pure, both profiles
	// must agree.
	for _, source := range []string{
		`(= 1 1)`, `(= "a" "b")`, `(> 2 1)`, `(< 1 2)`,
		`(= (+ 1 2 3) 6)`, `(= (* 3 4) 12)`,
		`(and true false)`, `(or true false)`, `(not false)`,
		`(contains "hello" "ell")`,
	} {
		legacy := legacyDecide(t, source)
		res := evaluate(t, source, nil)
		require.True(t, legacy.IsBool(), source)
		if legacy.Bool {
			assert.Equal(t, DecisionTrue, res.Decision, source)
		} else {
			assert.Equal(t, DecisionFalse, res.Decision, source)
		}
	}
}
