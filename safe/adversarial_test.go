package safe

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/PithomLabs/talang/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// assertSettled requires a hostile input to settle: no panic, a known
// error code or a valid decision, and a stable digest across runs.
func assertSettled(t *testing.T, ev *Evaluator, source string, snapshot *token.TaToken) *Result {
	t.Helper()
	first, firstErr := ev.Evaluate(context.Background(), source, snapshot)
	second, secondErr := ev.Evaluate(context.Background(), source, snapshot)
	if (firstErr == nil) != (secondErr == nil) {
		t.Fatalf("nondeterministic success for %q: %v vs %v", source, firstErr, secondErr)
	}
	require.Equal(t, first.Digest, second.Digest, "nondeterministic digest for %q", source)
	require.NotEmpty(t, first.Digest)
	if firstErr != nil {
		require.True(t, knownCodes[first.Error.Code], "unknown code %q for %q", first.Error.Code, source)
	}
	return first
}

func TestAdversarialNesting(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxSourceBytes = 1 << 20
	ev, err := NewEvaluator(cfg)
	require.NoError(t, err)
	deep := strings.Repeat("(", 100000) + "1" + strings.Repeat(")", 100000)
	res := assertSettled(t, ev, deep, nil)
	assert.Equal(t, CodeLimitDepth, res.Error.Code)

	unbalanced := strings.Repeat("(", 10)
	assertSettled(t, ev, unbalanced, nil)
	assertSettled(t, ev, strings.Repeat(")", 1000), nil)
}

func TestAdversarialWidth(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxSourceBytes = 1 << 20
	ev, err := NewEvaluator(cfg)
	require.NoError(t, err)
	var b strings.Builder
	b.WriteString("(and")
	for i := 0; i < 20000; i++ {
		b.WriteString(" (= 1 1)")
	}
	b.WriteString(")")
	res := assertSettled(t, ev, b.String(), nil)
	assert.Equal(t, CodeLimitNodes, res.Error.Code)
}

func TestAdversarialSourceSize(t *testing.T) {
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	res := assertSettled(t, ev, strings.Repeat("x", 1<<20), nil)
	assert.Equal(t, CodeLimitSource, res.Error.Code)
}

func TestAdversarialQuotesAndBytes(t *testing.T) {
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	hostile := []string{
		`"((("`, `'((('`, `"unterminated`, `'unterminated`,
		`"escaped \" paren ("`, `'it\'s ('`, `""""""`, `''''''`,
		"null\x00byte", "\xff\xfe\x80", "\xef\xbb\xbfBOM (= 1 1)",
		"(= \"a\" \"a\"\x00)", "(= 1\t1\r\n2)",
		strings.Repeat("\\", 5000),
		strings.Repeat("\"a", 5000),
	}
	for _, src := range hostile {
		assertSettled(t, ev, src, fuzzSnapshot())
	}
}

func TestAdversarialDangerousNames(t *testing.T) {
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	for _, src := range []string{
		`(set x 1)`, `(set (. a) 1)`, `(! mytemplate)`,
		`(setTemplate t 1)`, `(template 1 2)`,
		`(setTemplate "x" (= 1 1))`, `(SET X 1)`,
	} {
		res, err := ev.Evaluate(context.Background(), src, fuzzSnapshot())
		require.Error(t, err, src)
		assert.Equal(t, CodeUnknownFunction, res.Error.Code, src)
	}
	// A bare template-looking atom executes nothing: it is a string, and
	// a string is not a rule decision.
	res, err := ev.Evaluate(context.Background(), `!bare`, fuzzSnapshot())
	require.Error(t, err)
	assert.Equal(t, CodeResultType, res.Error.Code)
}

func TestAdversarialUnknownStorm(t *testing.T) {
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	src := "(frobnicate (frobnicate (frobnicate (frobnicate 1))))"
	res := assertSettled(t, ev, src, fuzzSnapshot())
	assert.Equal(t, CodeUnknownFunction, res.Error.Code)
}

func TestAdversarialBigStrings(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxSourceBytes = 1 << 20
	ev, err := NewEvaluator(cfg)
	require.NoError(t, err)
	big := strings.Repeat("a", 100000)
	res, err := ev.Evaluate(context.Background(), fmt.Sprintf("(= %q %q)", big, big), nil)
	require.NoError(t, err)
	assert.Equal(t, DecisionTrue, res.Decision)
}

func TestAdversarialDeepPaths(t *testing.T) {
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	segs := make([]string, 0, 100)
	for i := 0; i < 100; i++ {
		segs = append(segs, fmt.Sprintf("k%d", i))
	}
	res, err := ev.Evaluate(context.Background(), "(. "+strings.Join(segs, " ")+")", fuzzSnapshot())
	require.NoError(t, err)
	assert.Equal(t, DecisionIndeterminate, res.Decision)
}

func TestAdversarialNameCase(t *testing.T) {
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	res, err := ev.Evaluate(context.Background(), `(And true true)`, nil)
	require.NoError(t, err)
	assert.Equal(t, DecisionTrue, res.Decision)
}

func TestAdversarialWideSnapshot(t *testing.T) {
	ev, err := NewEvaluator(DefaultConfig())
	require.NoError(t, err)
	wide := map[string]*token.TaToken{}
	for i := 0; i < 60000; i++ {
		wide[fmt.Sprintf("k%d", i)] = token.NewString("v")
	}
	res := assertSettled(t, ev, `(= 1 1)`, token.NewMap(wide))
	assert.Equal(t, CodeLimitNodes, res.Error.Code)
}
