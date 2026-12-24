package interpreter

import (
	"fmt"
	"strings"

	"github.com/PithomLabs/talang/token"
)

type MaxRecursiveLevelReachedError struct {
	Level int
}

func (err MaxRecursiveLevelReachedError) Error() string {
	return fmt.Sprintf("Max recursive level (%d) reached", err.Level)
}

type FunctionNotFoundError struct {
	token           *token.TaToken
	CollectedErrors []error
}

func (err FunctionNotFoundError) Error() string {
	var builder strings.Builder

	fmt.Fprintf(&builder, "Found no function for `%s'", err.token.Stringify())

	for i := 0; i < len(err.CollectedErrors); i++ {
		builder.WriteRune('\n')
		builder.WriteString("  ")
		builder.WriteString(err.CollectedErrors[i].Error())
	}
	return builder.String()
}

// Unwrap exposes collected signature errors so callers can distinguish
// an unknown function (no collected errors) from a type or arity
// mismatch (collected FunctionNotRanError values).
func (err FunctionNotFoundError) Unwrap() []error {
	return err.CollectedErrors
}

type FunctionError struct {
	function   *TaFunction
	StackTrace error
	error
}

func (err FunctionError) Error() string {
	return fmt.Sprintf("Error in function `%s': %s", err.function.CommonSignature.String(), err.error.Error())
}

func (err FunctionError) Unwrap() error {
	return err.error
}

type FunctionErrors struct {
	Errors []FunctionError
	token  *token.TaToken
}

func (err FunctionErrors) Error() string {
	var builder strings.Builder

	fmt.Fprintf(&builder, "Errors in `%s':", err.token.Stringify())

	for i := 0; i < len(err.Errors); i++ {
		builder.WriteRune('\n')
		builder.WriteString("  ")
		builder.WriteString(err.Errors[i].Error())
	}
	return builder.String()
}

func (err FunctionErrors) Unwrap() []error {
	errs := make([]error, len(err.Errors))
	for i := range err.Errors {
		errs[i] = err.Errors[i]
	}
	return errs
}

type FunctionNotRanError struct {
	function *TaFunction
	Reason   error
}

func (err FunctionNotRanError) Error() string {
	return fmt.Sprintf("Not Running Function `%s': %s", err.function.CommonSignature.String(), err.Reason.Error())
}

// StepBudgetExceededError reports that evaluation consumed more steps
// than MaxSteps allows. The step count resets on every Evaluate call.
type StepBudgetExceededError struct {
	Limit int
}

func (err StepBudgetExceededError) Error() string {
	return fmt.Sprintf("Step budget (%d) exceeded", err.Limit)
}

// EvaluationCanceledError reports that the interpreter context was
// canceled or expired during evaluation.
type EvaluationCanceledError struct {
	Err error
}

func (err EvaluationCanceledError) Error() string {
	return fmt.Sprintf("Evaluation cancelled: %s", err.Err.Error())
}

func (err EvaluationCanceledError) Unwrap() error {
	return err.Err
}
