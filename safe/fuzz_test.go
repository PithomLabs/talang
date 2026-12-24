package safe

import (
	"context"
	"testing"

	"github.com/PithomLabs/talang/token"
)

// fuzzSnapshot exercises every value shape the evaluator accepts.
func fuzzSnapshot() *token.TaToken {
	return token.NewMap(map[string]*token.TaToken{
		"s":    token.NewString("hello"),
		"n":    token.NewDecimalFromString("42.5"),
		"b":    token.NewBool(true),
		"null": token.NewNull(),
		"miss": token.NewMissing("withheld: test fixture"),
		"list": token.NewList(token.NewString("x"), token.NewDecimalFromString("1")),
		"deep": token.NewMap(map[string]*token.TaToken{
			"deeper": token.NewMap(map[string]*token.TaToken{"leaf": token.NewString("v")}),
		}),
	})
}

var knownCodes = map[string]bool{
	CodeParse:           true,
	CodeUnknownFunction: true,
	CodeType:            true,
	CodeResultType:      true,
	CodeEval:            true,
	CodeSnapshotInvalid: true,
	CodeLimitSource:     true,
	CodeLimitDepth:      true,
	CodeLimitNodes:      true,
	CodeLimitSteps:      true,
	CodeLimitOutput:     true,
	CodeLimitCancelled:  true,
}

// FuzzEvaluate fuzzes the full safe pipeline: arbitrary source against a
// fixed rich snapshot must never panic, must classify every failure
// with a known code, and must digest deterministically.
func FuzzEvaluate(f *testing.F) {
	seeds := []string{
		`(= 1 1)`,
		`(and (= (. s) "hello") (> (. n) 40) (. b))`,
		`(or (. null) (. miss) (. nowhere))`,
		`(not (exists (. nowhere)))`,
		`(if 1 2 3)`,
		`(set x 1)`,
		`(! template)`,
		`((((((((((1))))))))))`,
		`"((("`,
		`'((('`,
		`"unterminated`,
		`"escaped \" quote"`,
		`\\`,
		``,
		`   `,
		`(`,
		`)`,
		`(((((`,
		`(? ! ;)`,
		"null\x00byte",
		"\xff\xfe invalid utf8 \x80",
		"(concat \"a\" \"b\")",
		"(+ 1 2 3 4 5)",
		"(item (. list) 0)",
		"(head (. list))",
		"(>= (count (. list)) 2)",
		"(before 2025-01-01T00:00:00Z 2026-01-01T00:00:00Z)",
		"(= (parseTime \"2026-01-02T15:04:05Z\") 2026-01-02T15:04:05Z)",
		"(= (year 2026-01-02T15:04:05Z) \"2026\")",
		"(fn (x) x)",
		"(map (. list) x x)",
		"(do 1 2)",
		"(catch 1 2)",
		"(kv (. deep))",
		"(list 1 2)",
		"(= (. deep deeper leaf) \"v\")",
		"(= (. deep deeper nowhere) 1)",
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	ev, err := NewEvaluator(DefaultConfig())
	if err != nil {
		f.Fatal(err)
	}
	snapshot := fuzzSnapshot()
	f.Fuzz(func(t *testing.T, src string) {
		first, firstErr := ev.Evaluate(context.Background(), src, snapshot)
		second, secondErr := ev.Evaluate(context.Background(), src, snapshot)
		if (firstErr == nil) != (secondErr == nil) {
			t.Fatalf("nondeterministic success: %v vs %v", firstErr, secondErr)
		}
		if first.Digest == "" || first.Digest != second.Digest {
			t.Fatalf("nondeterministic digest: %q vs %q", first.Digest, second.Digest)
		}
		if firstErr != nil {
			if !knownCodes[first.Error.Code] {
				t.Fatalf("unknown error code %q: %s", first.Error.Code, first.Error.Message)
			}
			return
		}
		switch first.Decision {
		case DecisionTrue, DecisionFalse, DecisionIndeterminate:
		default:
			t.Fatalf("invalid decision %q", first.Decision)
		}
	})
}
