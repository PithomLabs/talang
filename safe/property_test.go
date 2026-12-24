package safe

import (
	"testing"

	"github.com/PithomLabs/talang/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// kleeneSnapshot provides one operand of every effective truth value:
// true, false, missing (absent key) and null (explicit null leaf, which
// behaves as missing inside the connectives).
func kleeneSnapshot() *token.TaToken {
	return token.NewMap(map[string]*token.TaToken{
		"t": token.NewBool(true),
		"f": token.NewBool(false),
		"n": token.NewNull(),
	})
}

func kleeneRef(op, a, b string) Decision {
	rank := map[string]int{"t": 2, "f": 0, "m": 1, "n": 1}
	ra, rb := rank[a], rank[b]
	switch op {
	case "and":
		return []Decision{DecisionFalse, DecisionIndeterminate, DecisionTrue}[min3(ra, rb)]
	case "or":
		return []Decision{DecisionFalse, DecisionIndeterminate, DecisionTrue}[max3(ra, rb)]
	}
	panic("unknown op " + op)
}

func min3(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max3(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func kleeneExpr(operand string) string {
	if operand == "m" {
		return "(. nowhere)"
	}
	return "(. " + operand + ")"
}

func TestKleeneMatrices(t *testing.T) {
	operands := []string{"t", "f", "m", "n"}
	for _, op := range []string{"and", "or"} {
		for _, a := range operands {
			for _, b := range operands {
				source := "(" + op + " " + kleeneExpr(a) + " " + kleeneExpr(b) + ")"
				res := evaluate(t, source, kleeneSnapshot())
				assert.Equal(t, kleeneRef(op, a, b), res.Decision, source)
			}
		}
	}
	for operand, want := range map[string]Decision{
		"t": DecisionFalse, "f": DecisionTrue,
		"m": DecisionIndeterminate, "n": DecisionIndeterminate,
	} {
		source := "(not " + kleeneExpr(operand) + ")"
		res := evaluate(t, source, kleeneSnapshot())
		assert.Equal(t, want, res.Decision, source)
	}
}

func TestDigestDeterminismOverRuns(t *testing.T) {
	snapshot := collectionSnapshot()
	first := evaluate(t, `(and (= (. vendor tier) "gold") (>= (sum (. vendor scores)) 4) (not (isEmpty (. vendor tags))))`, snapshot)
	for i := 0; i < 100; i++ {
		next := evaluate(t, `(and (= (. vendor tier) "gold") (>= (sum (. vendor scores)) 4) (not (isEmpty (. vendor tags))))`, snapshot)
		require.Equal(t, first.Digest, next.Digest, "run %d", i)
		require.Equal(t, first.Matched, next.Matched, "run %d", i)
	}
}

func TestFailureDigestDeterminism(t *testing.T) {
	first := evaluateErr(t, `(= 1 "1")`, collectionSnapshot())
	for i := 0; i < 25; i++ {
		next := evaluateErr(t, `(= 1 "1")`, collectionSnapshot())
		require.Equal(t, first.Digest, next.Digest, "run %d", i)
	}
}
