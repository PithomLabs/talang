package safe

import (
	"errors"

	"github.com/PithomLabs/talang/interpreter"
	"github.com/PithomLabs/talang/token"
)

// Evaluation error codes. Codes are stable API: persisted evidence and
// ORC map on them, never on message text.
const (
	CodeParse           = "rule.parse"
	CodeUnknownFunction = "rule.unknown_function"
	CodeType            = "rule.type"
	CodeResultType      = "rule.result_type"
	CodeEval            = "rule.eval"
	CodeSnapshotInvalid = "snapshot.invalid"
	CodeLimitSource     = "limit.source"
	CodeLimitDepth      = "limit.depth"
	CodeLimitNodes      = "limit.nodes"
	CodeLimitSteps      = "limit.steps"
	CodeLimitOutput     = "limit.output"
	CodeLimitCancelled  = "limit.cancelled"
)

// Decision is the three-valued outcome of a rule evaluation.
type Decision string

const (
	// DecisionTrue means the rule decided true.
	DecisionTrue Decision = "true"
	// DecisionFalse means the rule decided false.
	DecisionFalse Decision = "false"
	// DecisionIndeterminate means no usable value could be resolved:
	// the outcome is unknown, never a silent false.
	DecisionIndeterminate Decision = "indeterminate"
)

// EvalError is a classified evaluation failure.
type EvalError struct {
	Code     string
	Message  string
	Function string
}

func (e *EvalError) Error() string {
	if e.Function == "" {
		return e.Code + ": " + e.Message
	}
	return e.Code + " in " + e.Function + ": " + e.Message
}

// Result is the complete outcome of one safe evaluation. Value is the
// verbatim top-level token: a Boolean for decisions, a Missing value
// (reason preserved) for indeterminate outcomes, nil when evaluation
// failed. Matched is the bounded call trace. Digest identifies the
// semantic output and never covers timestamps.
type Result struct {
	Decision           Decision
	Value              *token.TaToken
	Matched            []string
	Error              *EvalError
	Digest             string
	EvaluatorVersion   string
	FunctionSetVersion string
}

// GetError returns the evaluation error, tolerating a nil Result.
func (r *Result) GetError() *EvalError {
	if r == nil {
		return nil
	}
	return r.Error
}

// mapInterpreterError classifies an interpreter failure. Limit errors
// are detected through any wrapping; unknown functions (no candidate
// signatures) are distinguished from type or arity mismatches.
func mapInterpreterError(err error) *EvalError {
	var steps interpreter.StepBudgetExceededError
	if errors.As(err, &steps) {
		return &EvalError{Code: CodeLimitSteps, Message: steps.Error()}
	}
	var depthnose *interpreter.MaxRecursiveLevelReachedError
	if errors.As(err, &depthnose) {
		return &EvalError{Code: CodeLimitDepth, Message: depthnose.Error()}
	}
	var depth interpreter.MaxRecursiveLevelReachedError
	if errors.As(err, &depth) {
		return &EvalError{Code: CodeLimitDepth, Message: depth.Error()}
	}
	var canceled interpreter.EvaluationCanceledError
	if errors.As(err, &canceled) {
		return &EvalError{Code: CodeLimitCancelled, Message: canceled.Error()}
	}
	var notFound interpreter.FunctionNotFoundError
	if errors.As(err, &notFound) {
		if len(notFound.CollectedErrors) == 0 {
			return &EvalError{Code: CodeUnknownFunction, Message: notFound.Error()}
		}
		return &EvalError{Code: CodeType, Message: notFound.Error()}
	}
	var notFoundPtr *interpreter.FunctionNotFoundError
	if errors.As(err, &notFoundPtr) {
		if len(notFoundPtr.CollectedErrors) == 0 {
			return &EvalError{Code: CodeUnknownFunction, Message: notFoundPtr.Error()}
		}
		return &EvalError{Code: CodeType, Message: notFoundPtr.Error()}
	}
	var mismatch *typeMismatchError
	if errors.As(err, &mismatch) {
		return &EvalError{Code: CodeType, Message: mismatch.Error()}
	}
	return &EvalError{Code: CodeEval, Message: err.Error()}
}
