package safe

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/PithomLabs/talang/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func evaluateWithConfig(t *testing.T, cfg Config, source string, snapshot *token.TaToken) (*Result, error) {
	t.Helper()
	ev, err := NewEvaluator(cfg)
	require.NoError(t, err)
	return ev.Evaluate(context.Background(), source, snapshot)
}

func TestDeepNestingHitsDepthLimit(t *testing.T) {
	source := strings.Repeat("(", 200) + "1" + strings.Repeat(")", 200)
	res, err := evaluateWithConfig(t, DefaultConfig(), source, nil)
	require.Error(t, err)
	require.NotNil(t, res)
	assert.Equal(t, CodeLimitDepth, res.Error.Code)
	assert.NotEmpty(t, res.Digest)
}

func TestSourceSizeLimit(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxSourceBytes = 5
	res, err := evaluateWithConfig(t, cfg, `(= 1 1)`, nil)
	require.Error(t, err)
	assert.Equal(t, CodeLimitSource, res.Error.Code)
}

func TestNodeCountLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString("(and")
	for i := 0; i < 500; i++ {
		b.WriteString(" (= 1 1)")
	}
	b.WriteString(")")
	cfg := DefaultConfig()
	cfg.MaxNodes = 100
	res, err := evaluateWithConfig(t, cfg, b.String(), nil)
	require.Error(t, err)
	assert.Equal(t, CodeLimitNodes, res.Error.Code)
}

func TestStepBudgetLimit(t *testing.T) {
	var b strings.Builder
	b.WriteString("(and")
	for i := 0; i < 50; i++ {
		b.WriteString(" (= 1 1)")
	}
	b.WriteString(")")
	cfg := DefaultConfig()
	cfg.MaxSteps = 10
	res, err := evaluateWithConfig(t, cfg, b.String(), nil)
	require.Error(t, err)
	assert.Equal(t, CodeLimitSteps, res.Error.Code)
}

func TestOutputSizeLimit(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxOutputBytes = 10
	res, err := evaluateWithConfig(t, cfg, `(= 1 1)`, nil)
	require.Error(t, err)
	assert.Equal(t, CodeLimitOutput, res.Error.Code)
}

func TestCanceledContext(t *testing.T) {
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	res, err := ev.Evaluate(ctx, `(= 1 1)`, nil)
	require.Error(t, err)
	assert.Equal(t, CodeLimitCancelled, res.Error.Code)
}

func TestSnapshotMustBeDataOnlyMap(t *testing.T) {
	blocky := token.NewMap(map[string]*token.TaToken{
		"evil": {Kind: token.Token, String: "set", Children: []*token.TaToken{}},
	})
	for name, snapshot := range map[string]*token.TaToken{
		"scalar": token.NewString("nope"),
		"block":  blocky,
	} {
		res, err := evaluateWithConfig(t, DefaultConfig(), `(= 1 1)`, snapshot)
		require.Error(t, err, name)
		assert.Equal(t, CodeSnapshotInvalid, res.Error.Code, name)
	}
}

func TestSnapshotDepthAndWidthLimits(t *testing.T) {
	deep := token.NewString("leaf")
	for i := 0; i < 70; i++ {
		deep = token.NewMap(map[string]*token.TaToken{"n": deep})
	}
	res, err := evaluateWithConfig(t, DefaultConfig(), `(= 1 1)`, deep)
	require.Error(t, err)
	assert.Equal(t, CodeLimitDepth, res.Error.Code)

	wide := map[string]*token.TaToken{}
	for i := 0; i < 10; i++ {
		wide[fmt.Sprintf("k%d", i)] = token.NewString("v")
	}
	cfg := DefaultConfig()
	cfg.MaxNodes = 5
	res, err = evaluateWithConfig(t, cfg, `(= 1 1)`, token.NewMap(wide))
	require.Error(t, err)
	assert.Equal(t, CodeLimitNodes, res.Error.Code)
}

func TestSnapshotStringLimit(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxStringBytes = 4
	snapshot := token.NewMap(map[string]*token.TaToken{"s": token.NewString("abcde")})
	res, err := evaluateWithConfig(t, cfg, `(= 1 1)`, snapshot)
	require.Error(t, err)
	assert.Equal(t, CodeSnapshotInvalid, res.Error.Code)
}

func TestSnapshotIsNeverMutated(t *testing.T) {
	snapshot := testSnapshot()
	before, err := token.CanonicalJSON(snapshot)
	require.NoError(t, err)
	res := evaluate(t, `(and (= (. vendor tier) "gold") (> (. vendor score) 10))`, snapshot)
	assert.Equal(t, DecisionTrue, res.Decision)
	after, err := token.CanonicalJSON(snapshot)
	require.NoError(t, err)
	assert.Equal(t, string(before), string(after))
}

func TestConcurrentEvaluationsAgree(t *testing.T) {
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	const workers = 50
	digests := make([]string, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(n int) {
			defer wg.Done()
			res, err := ev.Evaluate(context.Background(), `(= (. vendor tier) "gold")`, testSnapshot())
			if err == nil {
				digests[n] = res.Digest
			}
		}(i)
	}
	wg.Wait()
	for i := 1; i < workers; i++ {
		assert.Equal(t, digests[0], digests[i])
		assert.NotEmpty(t, digests[i])
	}
}

func TestTopLevelResultTypes(t *testing.T) {
	for _, source := range []string{`(+ 1 2)`, `1`} {
		res := evaluateErr(t, source, testSnapshot())
		assert.Equal(t, CodeResultType, res.Error.Code, source)
	}
	res := evaluateErr(t, `(. vendor tags)`, collectionSnapshot())
	assert.Equal(t, CodeResultType, res.Error.Code)
}

func TestTopLevelNullIsIndeterminate(t *testing.T) {
	snapshot := token.NewMap(map[string]*token.TaToken{
		"vendor": token.NewMap(map[string]*token.TaToken{"cleared": token.NewNull()}),
	})
	res := evaluate(t, `(. vendor cleared)`, snapshot)
	assert.Equal(t, DecisionIndeterminate, res.Decision)
	require.NotNil(t, res.Value)
	assert.True(t, res.Value.IsNull())
}

func TestEmptySourceIsParseError(t *testing.T) {
	for _, source := range []string{"", "   \n\t "} {
		res, err := evaluateWithConfig(t, DefaultConfig(), source, nil)
		require.Error(t, err)
		assert.Equal(t, CodeParse, res.Error.Code)
	}
}

func TestExplanationIsCapped(t *testing.T) {
	var b strings.Builder
	b.WriteString("(and")
	for i := 0; i < 50; i++ {
		b.WriteString(" (= 1 1)")
	}
	b.WriteString(")")
	cfg := DefaultConfig()
	cfg.MaxExplanationEntries = 2
	first, err := evaluateWithConfig(t, cfg, b.String(), nil)
	require.NoError(t, err)
	assert.Len(t, first.Matched, 3)
	assert.Contains(t, first.Matched[2], "truncated")
	second, err := evaluateWithConfig(t, cfg, b.String(), nil)
	require.NoError(t, err)
	assert.Equal(t, first.Digest, second.Digest)
}

func TestFailingFunctionIsNamed(t *testing.T) {
	res := evaluateErr(t, `(= (/ 1 0) 0)`, nil)
	assert.Equal(t, "/", res.Error.Function)

	res = evaluateErr(t, `(= (item (. vendor tags) 9) "x")`, collectionSnapshot())
	assert.Equal(t, "item", res.Error.Function)
}

func TestFixedSetMembershipIsPinned(t *testing.T) {
	want := []string{
		"and", "or", "not", "=", "!=", ".",
		">", "<", ">=", "<=",
		"+", "-", "*", "/", "mod",
		"count", "min", "max", "head", "tail", "item",
		"contains", "startswith", "endswith",
		"before", "after", "betweentimes", "parsetime", "formattime",
		"year", "month", "day", "hour", "minute",
		"exists", "isEmpty", "sum", "concat",
	}
	var normalized []string
	for _, name := range want {
		normalized = append(normalized, strings.ToLower(name))
	}
	sort.Strings(normalized)

	var got []string
	for name := range fixedNames() {
		got = append(got, name)
	}
	sort.Strings(got)
	assert.Equal(t, normalized, got)
}

func TestFixedSetTakesNoUnevaluatedBlocks(t *testing.T) {
	for _, def := range fixedDefinitions() {
		for _, kind := range def.fn.CommonSignature.Arguments {
			assert.Zero(t, kind&token.Token, "function %s accepts Token args", def.name)
		}
	}
}
