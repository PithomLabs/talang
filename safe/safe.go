// Package safe implements the bounded, side-effect-free Talang evaluation
// profile used by ORC to evaluate business rules.
//
// The safe profile differs from the legacy interpreter in five ways:
//
//  1. Fixed function set. Each Evaluator carries its own explicit registry
//     (see Functions). Templates, set, higher-order functions, host
//     callbacks, wall-clock reads and data constructors are unavailable:
//     naming them is an unknown-function error.
//  2. Mandatory bounds. Source size, nesting depth, node count, evaluation
//     steps and output size are all capped; exceeding a bound is a typed
//     limit error, never a hang or a stack exhaustion.
//  3. Missing values. Absent bindings resolve to a typed Missing value
//     with a reason instead of an error, and Missing propagates through
//     operations to an indeterminate decision. Null (explicitly supplied)
//     stays distinct from Missing everywhere.
//  4. Kleene logic. and/or/not implement three-valued logic over
//     true/false/indeterminate; comparisons are strict same-domain.
//  5. Reproducible evidence. Every evaluation returns a canonical digest
//     over its semantic output plus a bounded call trace. Timestamps are
//     never part of the digest.
package safe

import "errors"

// EvaluatorVersion identifies the safe evaluation logic. Bump it when
// evaluation semantics change in any way that could alter a digest.
const EvaluatorVersion = "1"

// FunctionSetVersion identifies the fixed function set. Bump it when the
// set gains, loses or changes a function.
const FunctionSetVersion = "1"

// Config bounds one evaluation. Every bound is mandatory: a zero or
// negative bound fails validation and the evaluation never starts.
type Config struct {
	// MaxSourceBytes caps the rule source text.
	MaxSourceBytes int
	// MaxDepth caps both expression nesting and snapshot depth.
	MaxDepth int
	// MaxNodes caps AST nodes and snapshot nodes each.
	MaxNodes int
	// MaxSteps caps interpreter evaluation steps.
	MaxSteps int
	// MaxOutputBytes caps the canonical result encoding.
	MaxOutputBytes int
	// MaxStringBytes caps any single string in the snapshot or output.
	MaxStringBytes int
	// MaxExplanationEntries caps the recorded call trace.
	MaxExplanationEntries int
}

// DefaultConfig returns conservative bounds sized for business rules.
func DefaultConfig() Config {
	return Config{
		MaxSourceBytes:        16384,
		MaxDepth:              64,
		MaxNodes:              50000,
		MaxSteps:              200000,
		MaxOutputBytes:        65536,
		MaxStringBytes:        65536,
		MaxExplanationEntries: 128,
	}
}

// Validate rejects any non-positive bound.
func (c Config) Validate() error {
	if c.MaxSourceBytes <= 0 {
		return errors.New("safe: MaxSourceBytes must be positive")
	}
	if c.MaxDepth <= 0 {
		return errors.New("safe: MaxDepth must be positive")
	}
	if c.MaxNodes <= 0 {
		return errors.New("safe: MaxNodes must be positive")
	}
	if c.MaxSteps <= 0 {
		return errors.New("safe: MaxSteps must be positive")
	}
	if c.MaxOutputBytes <= 0 {
		return errors.New("safe: MaxOutputBytes must be positive")
	}
	if c.MaxStringBytes <= 0 {
		return errors.New("safe: MaxStringBytes must be positive")
	}
	if c.MaxExplanationEntries <= 0 {
		return errors.New("safe: MaxExplanationEntries must be positive")
	}
	return nil
}
