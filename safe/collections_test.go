package safe

import (
	"testing"

	"github.com/PithomLabs/talang/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func collectionSnapshot() *token.TaToken {
	return token.NewMap(map[string]*token.TaToken{
		"vendor": token.NewMap(map[string]*token.TaToken{
			"tier":    token.NewString("gold"),
			"cleared": token.NewNull(),
			"tags": token.NewList(
				token.NewString("a"),
				token.NewString("b"),
			),
			"empty": token.NewList(),
			"scores": token.NewList(
				token.NewDecimalFromString("1.5"),
				token.NewDecimalFromString("2.5"),
			),
			"mixed": token.NewList(
				token.NewDecimalFromString("1"),
				token.NewString("nope"),
			),
			"holey": token.NewList(
				token.NewDecimalFromString("1"),
				token.NewMissing("stale fact: scores[1]"),
			),
		}),
	})
}

func TestExistsPresence(t *testing.T) {
	cases := []struct {
		source   string
		decision Decision
	}{
		{`(exists (. vendor tier))`, DecisionTrue},
		{`(exists (. vendor nowhere))`, DecisionFalse},
		{`(exists (. vendor cleared))`, DecisionTrue},
		{`(exists "literal")`, DecisionTrue},
	}
	for _, tc := range cases {
		res := evaluate(t, tc.source, collectionSnapshot())
		assert.Equal(t, tc.decision, res.Decision, tc.source)
	}
}

func TestIsEmpty(t *testing.T) {
	cases := []struct {
		source   string
		decision Decision
	}{
		{`(isEmpty "")`, DecisionTrue},
		{`(isEmpty "x")`, DecisionFalse},
		{`(isEmpty (. vendor empty))`, DecisionTrue},
		{`(isEmpty (. vendor tags))`, DecisionFalse},
		{`(isEmpty (. vendor cleared))`, DecisionTrue},
	}
	for _, tc := range cases {
		res := evaluate(t, tc.source, collectionSnapshot())
		assert.Equal(t, tc.decision, res.Decision, tc.source)
	}
}

func TestIsEmptyMissingIsIndeterminate(t *testing.T) {
	res := evaluate(t, `(isEmpty (. vendor nowhere))`, collectionSnapshot())
	assert.Equal(t, DecisionIndeterminate, res.Decision)
}

func TestIsEmptyRejectsNonEmptyables(t *testing.T) {
	res := evaluateErr(t, `(isEmpty 5)`, nil)
	assert.Equal(t, "rule.type", res.Error.Code)
}

func TestSumCountMinMax(t *testing.T) {
	cases := []struct {
		source   string
		decision Decision
	}{
		{`(= (sum (. vendor scores)) 4)`, DecisionTrue},
		{`(= (count (. vendor tags)) 2)`, DecisionTrue},
		{`(= (count (. vendor empty)) 0)`, DecisionTrue},
		{`(= (min (. vendor scores)) 1.5)`, DecisionTrue},
		{`(= (max (. vendor scores)) 2.5)`, DecisionTrue},
	}
	for _, tc := range cases {
		res := evaluate(t, tc.source, collectionSnapshot())
		assert.Equal(t, tc.decision, res.Decision, tc.source)
	}
}

func TestAggregatesPropagateMissingElements(t *testing.T) {
	for _, source := range []string{`(sum (. vendor holey))`, `(min (. vendor holey))`, `(max (. vendor holey))`} {
		res := evaluate(t, source, collectionSnapshot())
		assert.Equal(t, DecisionIndeterminate, res.Decision, source)
		require.NotNil(t, res.Value)
		assert.Contains(t, res.Value.MissingReason, "stale fact", source)
	}
}

func TestAggregatesRejectMixedElements(t *testing.T) {
	for _, source := range []string{`(= (sum (. vendor mixed)) 0)`, `(= (min (. vendor mixed)) 0)`, `(= (max (. vendor mixed)) 0)`} {
		res := evaluateErr(t, source, collectionSnapshot())
		assert.Equal(t, "rule.eval", res.Error.Code, source)
	}
}

func TestHeadTailItem(t *testing.T) {
	cases := []struct {
		source   string
		decision Decision
	}{
		{`(= (head (. vendor tags)) "a")`, DecisionTrue},
		{`(= (count (tail (. vendor tags))) 1)`, DecisionTrue},
		{`(= (item (. vendor tags) 1) "b")`, DecisionTrue},
	}
	for _, tc := range cases {
		res := evaluate(t, tc.source, collectionSnapshot())
		assert.Equal(t, tc.decision, res.Decision, tc.source)
	}
}

func TestHeadOfEmptyIsMissing(t *testing.T) {
	res := evaluate(t, `(head (. vendor empty))`, collectionSnapshot())
	assert.Equal(t, DecisionIndeterminate, res.Decision)
	require.NotNil(t, res.Value)
	assert.Contains(t, res.Value.MissingReason, "empty list")
}

func TestHeadOfMissingIsMissing(t *testing.T) {
	res := evaluate(t, `(head (. vendor nowhere))`, collectionSnapshot())
	assert.Equal(t, DecisionIndeterminate, res.Decision)
}

func TestItemOutOfBoundsIsEvalError(t *testing.T) {
	for _, source := range []string{`(= (item (. vendor tags) 5) "x")`, `(= (item (. vendor tags) -1) "x")`} {
		res := evaluateErr(t, source, collectionSnapshot())
		assert.Equal(t, "rule.eval", res.Error.Code, source)
	}
}
