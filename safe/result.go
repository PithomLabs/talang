package safe

import (
	"errors"
	"strings"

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

// classifyNotFound distinguishes an unknown function from a type or
// arity mismatch. Collected post-evaluation errors prove a type
// mismatch; otherwise the called name decides, because the dispatch
// pre-filter skips non-matching candidates silently.
func classifyNotFound(message string, collected int) *EvalError {
	if collected > 0 {
		return &EvalError{Code: CodeType, Message: message}
	}
	if fixedNames()[calledName(message)] {
		return &EvalError{Code: CodeType, Message: message}
	}
	return &EvalError{Code: CodeUnknownFunction, Message: message}
}

// calledName extracts the head symbol from a "Found no function for
// `(head ...)'" message. It returns "" when the shape is unexpected,
// which classifies as an unknown function.
func calledName(message string) string {
	start := strings.Index(message, "`(")
	if start < 0 {
		return ""
	}
	rest := message[start+2:]
	end := strings.IndexAny(rest, " )")
	if end <= 0 {
		return ""
	}
	return strings.ToLower(rest[:end])
}

// mapInterpreterError classifies an interpreter failure. Limit errors
// are detected through any wrapping; unknown functions are
// distinguished from type or arity mismatches.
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
		return classifyNotFound(notFound.Error(), len(notFound.CollectedErrors))
	}
	var notFoundPtr *interpreter.FunctionNotFoundError
	if errors.As(err, &notFoundPtr) {
		return classifyNotFound(notFoundPtr.Error(), len(notFoundPtr.CollectedErrors))
	}
	var mismatch *typeMismatchError
	if errors.As(err, &mismatch) {
		return &EvalError{Code: CodeType, Message: mismatch.Error()}
	}
	return &EvalError{Code: CodeEval, Message: err.Error()}
}
