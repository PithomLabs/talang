package safe

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStringPredicates(t *testing.T) {
	cases := []struct {
		source   string
		decision Decision
	}{
		{`(contains "hello world" "world")`, DecisionTrue},
		{`(contains "hello" "z")`, DecisionFalse},
		{`(startsWith "abc" "a")`, DecisionTrue},
		{`(startsWith "abc" "b")`, DecisionFalse},
		{`(endsWith "abc" "c")`, DecisionTrue},
		{`(endsWith "abc" "b")`, DecisionFalse},
		{`(contains (. vendor tier) "old")`, DecisionTrue},
	}
	for _, tc := range cases {
		res := evaluate(t, tc.source, testSnapshot())
		assert.Equal(t, tc.decision, res.Decision, tc.source)
	}
}

func TestConcat(t *testing.T) {
	res := evaluate(t, `(= (concat "a" "b" "c") "abc")`, nil)
	assert.Equal(t, DecisionTrue, res.Decision)
}

func TestTimeComparisons(t *testing.T) {
	cases := []struct {
		source   string
		decision Decision
	}{
		{`(before 2025-01-01T00:00:00Z 2026-01-01T00:00:00Z)`, DecisionTrue},
		{`(before 2026-01-01T00:00:00Z 2025-01-01T00:00:00Z)`, DecisionFalse},
		{`(after 2026-01-01T00:00:00Z 2025-01-01T00:00:00Z)`, DecisionTrue},
		{`(betweenTimes 2025-06-01T00:00:00Z 2025-01-01T00:00:00Z 2025-12-31T00:00:00Z)`, DecisionTrue},
		{`(betweenTimes 2025-01-01T00:00:00Z 2025-01-01T00:00:00Z 2025-12-31T00:00:00Z)`, DecisionFalse},
	}
	for _, tc := range cases {
		res := evaluate(t, tc.source, nil)
		assert.Equal(t, tc.decision, res.Decision, tc.source)
	}
}

func TestParseAndFormatTime(t *testing.T) {
	res := evaluate(t, `(= (parseTime "2026-01-02T15:04:05Z") 2026-01-02T15:04:05Z)`, nil)
	assert.Equal(t, DecisionTrue, res.Decision)

	res = evaluate(t, `(= (formatTime 2026-01-02T15:04:05Z) "2026-01-02T15:04:05Z")`, nil)
	assert.Equal(t, DecisionTrue, res.Decision)
}

func TestTimeAccessors(t *testing.T) {
	cases := []struct {
		source   string
		decision Decision
	}{
		{`(= (year 2026-01-02T15:04:05Z) "2026")`, DecisionTrue},
		{`(= (month 2026-01-02T15:04:05Z) "1")`, DecisionTrue},
		{`(= (day 2026-01-02T15:04:05Z) "2")`, DecisionTrue},
		{`(= (hour 2026-01-02T15:04:05Z) "15")`, DecisionTrue},
		{`(= (minute 2026-01-02T15:04:05Z) "4")`, DecisionTrue},
	}
	for _, tc := range cases {
		res := evaluate(t, tc.source, nil)
		assert.Equal(t, tc.decision, res.Decision, tc.source)
	}
}

func TestExcludedTimeFunctionsAreUnknown(t *testing.T) {
	for _, source := range []string{
		`(days 2026-01-01T00:00:00Z)`,
		`(date 2026-01-01T00:00:00Z)`,
		`(monthDay 2026-01-01T00:00:00Z)`,
		`(weekday 2026-01-01T00:00:00Z)`,
		`(matchTime 2026-01-01T00:00:00Z 2026-01-01T00:00:00Z)`,
		`(daysBetween 2026-01-01T00:00:00Z 2026-01-02T00:00:00Z)`,
		`(addDuration 2026-01-01T00:00:00Z 10)`,
	} {
		res := evaluateErr(t, source, nil)
		assert.Equal(t, "rule.unknown_function", res.Error.Code, source)
	}
}
