package safe

import (
	"testing"

	"github.com/PithomLabs/talang/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOrderComparisons(t *testing.T) {
	cases := []struct {
		source   string
		decision Decision
	}{
		{`(> 2 1)`, DecisionTrue},
		{`(> 1 2)`, DecisionFalse},
		{`(< 1 2)`, DecisionTrue},
		{`(>= 2 2)`, DecisionTrue},
		{`(<= 1 2)`, DecisionTrue},
		{`(<= 3 2)`, DecisionFalse},
		{`(> 2026-01-02T00:00:00Z 2025-01-01T00:00:00Z)`, DecisionTrue},
		{`(< 2025-01-01T00:00:00Z 2026-01-02T00:00:00Z)`, DecisionTrue},
		{`(>= (. vendor score) 80)`, DecisionTrue},
	}
	for _, tc := range cases {
		res := evaluate(t, tc.source, testSnapshot())
		assert.Equal(t, tc.decision, res.Decision, tc.source)
	}
}

func TestOrderComparisonRejectsMixedAndStringDomains(t *testing.T) {
	for _, source := range []string{`(< 1 "a")`, `(< "b" "a")`, `(> 1 2026-01-02T00:00:00Z)`} {
		res := evaluateErr(t, source, nil)
		assert.Equal(t, "rule.type", res.Error.Code, source)
	}
}

func TestOrderComparisonPropagatesMissing(t *testing.T) {
	res := evaluate(t, `(> (. vendor nowhere) 1)`, testSnapshot())
	assert.Equal(t, DecisionIndeterminate, res.Decision)
}

func TestArithmetic(t *testing.T) {
	cases := []struct {
		source   string
		decision Decision
	}{
		{`(= (+ 1 2 3) 6)`, DecisionTrue},
		{`(= (- 5 8) -3)`, DecisionTrue},
		{`(= (* 3 4) 12)`, DecisionTrue},
		{`(= (/ 7 2) 3.5)`, DecisionTrue},
		{`(= (mod 7 3) 1)`, DecisionTrue},
		{`(= (+ (. vendor score) 12.5) 100)`, DecisionTrue},
	}
	for _, tc := range cases {
		res := evaluate(t, tc.source, testSnapshot())
		assert.Equal(t, tc.decision, res.Decision, tc.source)
	}
}

func TestDivisionByZeroIsEvalError(t *testing.T) {
	for _, source := range []string{`(= (/ 1 0) 0)`, `(= (mod 5 0) 0)`} {
		res := evaluateErr(t, source, nil)
		assert.Equal(t, "rule.eval", res.Error.Code, source)
	}
}

func TestArithmeticPropagatesMissing(t *testing.T) {
	res := evaluate(t, `(+ (. vendor nowhere) 1)`, testSnapshot())
	assert.Equal(t, DecisionIndeterminate, res.Decision)
}

func TestNullOperandIsIndeterminate(t *testing.T) {
	snapshot := token.NewMap(map[string]*token.TaToken{
		"vendor": token.NewMap(map[string]*token.TaToken{
			"cleared": token.NewNull(),
		}),
	})
	res := evaluate(t, `(= (. vendor cleared) "yes")`, snapshot)
	assert.Equal(t, DecisionIndeterminate, res.Decision)
	require.NotNil(t, res.Value)
	assert.Contains(t, res.Value.MissingReason, "null operand")
}
