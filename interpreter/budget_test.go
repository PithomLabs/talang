package interpreter_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/PithomLabs/talang"
	"github.com/PithomLabs/talang/interpreter"
	"github.com/PithomLabs/talang/lexer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func budgetExpr() string {
	parts := make([]string, 0, 200)
	for i := 0; i < 200; i++ {
		parts = append(parts, "(= 1 1)")
	}
	return "(and " + strings.Join(parts, " ") + ")"
}

func TestNilStepBudgetPreservesLegacyBehavior(t *testing.T) {
	interp := talang.MustNewInterpreter()
	require.NoError(t, interp.Evaluate(lexer.MustLex(budgetExpr())))
}

func TestStepBudgetExhaustionIsTypedError(t *testing.T) {
	interp := talang.MustNewInterpreter()
	steps := 5
	interp.MaxSteps = &steps
	err := interp.Evaluate(lexer.MustLex(budgetExpr()))
	require.Error(t, err)
	var budgetErr interpreter.StepBudgetExceededError
	require.True(t, errors.As(err, &budgetErr), "expected StepBudgetExceededError, got %T", err)
	assert.Equal(t, 5, budgetErr.Limit)
}

func TestGenerousStepBudgetPasses(t *testing.T) {
	interp := talang.MustNewInterpreter()
	steps := 100000
	interp.MaxSteps = &steps
	require.NoError(t, interp.Evaluate(lexer.MustLex(budgetExpr())))
}

func TestStepBudgetResetsBetweenEvaluations(t *testing.T) {
	interp := talang.MustNewInterpreter()
	steps := 100000
	interp.MaxSteps = &steps
	expr := budgetExpr()
	require.NoError(t, interp.Evaluate(lexer.MustLex(expr)))
	require.NoError(t, interp.Evaluate(lexer.MustLex(expr)))
}

func TestCanceledContextAbortsEvaluation(t *testing.T) {
	interp := talang.MustNewInterpreter()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	interp.Context = ctx
	err := interp.Evaluate(lexer.MustLex(budgetExpr()))
	require.Error(t, err)
	var canceledErr interpreter.EvaluationCanceledError
	require.True(t, errors.As(err, &canceledErr), "expected EvaluationCanceledError, got %T", err)
}

func TestBackgroundContextEvaluates(t *testing.T) {
	interp := talang.MustNewInterpreter()
	interp.Context = context.Background()
	require.NoError(t, interp.Evaluate(lexer.MustLex("(= 1 1)")))
}
