package safe

import (
	"context"
	"testing"

	"github.com/PithomLabs/talang/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testSnapshot() *token.TaToken {
	return token.NewMap(map[string]*token.TaToken{
		"vendor": token.NewMap(map[string]*token.TaToken{
			"tier":   token.NewString("gold"),
			"score":  token.NewDecimalFromString("87.5"),
			"active": token.NewBool(true),
		}),
	})
}

func evaluate(t *testing.T, source string, snapshot *token.TaToken) *Result {
	t.Helper()
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	res, err := ev.Evaluate(context.Background(), source, snapshot)
	require.NoError(t, err, "evaluation failed: %+v", res.GetError())
	require.NotNil(t, res)
	return res
}

func evaluateErr(t *testing.T, source string, snapshot *token.TaToken) *Result {
	t.Helper()
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	res, err := ev.Evaluate(context.Background(), source, snapshot)
	require.Error(t, err)
	require.NotNil(t, res, "failure evidence must still be returned")
	require.NotNil(t, res.Error)
	return res
}

func TestEvaluateStrictEquality(t *testing.T) {
	res := evaluate(t, `(= 1 1)`, nil)
	assert.Equal(t, DecisionTrue, res.Decision)
	assert.Equal(t, "1", EvaluatorVersion)
	assert.Equal(t, EvaluatorVersion, res.EvaluatorVersion)
	assert.Equal(t, FunctionSetVersion, res.FunctionSetVersion)
	assert.NotEmpty(t, res.Matched)
	assert.NotEmpty(t, res.Digest)

	res = evaluate(t, `(= 1 2)`, nil)
	assert.Equal(t, DecisionFalse, res.Decision)
}

func TestEvaluateCrossTypeComparisonIsTypeError(t *testing.T) {
	res := evaluateErr(t, `(= 1 "1")`, nil)
	assert.Equal(t, "rule.type", res.Error.Code)
}

func TestEvaluateUnknownFunction(t *testing.T) {
	for _, source := range []string{`(set x 1)`, `(fn (x) x)`, `(map (list 1) x x)`, `(do 1)`, `(catch 1 2)`, `(days 1)`} {
		res := evaluateErr(t, source, nil)
		assert.Equal(t, "rule.unknown_function", res.Error.Code, source)
	}
}

func TestEvaluateBindingResolution(t *testing.T) {
	res := evaluate(t, `(= (. vendor tier) "gold")`, testSnapshot())
	assert.Equal(t, DecisionTrue, res.Decision)

	res = evaluate(t, `(= (. vendor tier) "silver")`, testSnapshot())
	assert.Equal(t, DecisionFalse, res.Decision)
}

func TestEvaluateMissingAttributeIsIndeterminate(t *testing.T) {
	res := evaluate(t, `(= (. vendor missing_attr) "gold")`, testSnapshot())
	assert.Equal(t, DecisionIndeterminate, res.Decision)
	require.NotNil(t, res.Value)
	require.True(t, res.Value.IsMissing())
	assert.Contains(t, res.Value.MissingReason, "missing_attr")
}

func TestEvaluateKleeneLogic(t *testing.T) {
	res := evaluate(t, `(and true (. vendor nowhere))`, testSnapshot())
	assert.Equal(t, DecisionIndeterminate, res.Decision)

	res = evaluate(t, `(and false (. vendor nowhere))`, testSnapshot())
	assert.Equal(t, DecisionFalse, res.Decision)

	res = evaluate(t, `(or false (. vendor nowhere))`, testSnapshot())
	assert.Equal(t, DecisionIndeterminate, res.Decision)

	res = evaluate(t, `(or true (. vendor nowhere))`, testSnapshot())
	assert.Equal(t, DecisionTrue, res.Decision)

	res = evaluate(t, `(not (. vendor nowhere))`, testSnapshot())
	assert.Equal(t, DecisionIndeterminate, res.Decision)

	res = evaluate(t, `(not true)`, nil)
	assert.Equal(t, DecisionFalse, res.Decision)
}

func TestEvaluateDigestStable(t *testing.T) {
	first := evaluate(t, `(and (= (. vendor tier) "gold") (. vendor active))`, testSnapshot())
	second := evaluate(t, `(and (= (. vendor tier) "gold") (. vendor active))`, testSnapshot())
	assert.Equal(t, first.Digest, second.Digest)
}
