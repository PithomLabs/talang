package safe

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/PithomLabs/talang/interpreter"
	"github.com/PithomLabs/talang/lexer"
	"github.com/PithomLabs/talang/token"
)

// Evaluator evaluates rule expressions under the safe profile. An
// Evaluator carries no mutable state and is safe for concurrent use;
// every Evaluate call builds a private interpreter, registry and trace.
type Evaluator struct {
	config Config
}

// NewEvaluator validates the config and returns an Evaluator.
func NewEvaluator(c Config) (*Evaluator, error) {
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &Evaluator{config: c}, nil
}

// Evaluate parses and evaluates one rule expression against a snapshot.
// The snapshot must be a data-only map (see validateSnapshot); nil
// behaves as an empty snapshot. The returned Result always carries the
// semantic digest, including on failure. The returned error is non-nil
// exactly when Result.Error is set.
func (e *Evaluator) Evaluate(ctx context.Context, source string, snapshot *token.TaToken) (*Result, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	rec := &recorder{max: e.config.MaxExplanationEntries}
	fail := func(code, message, function string) (*Result, error) {
		res := &Result{
			Decision:           "",
			Matched:            rec.matched(),
			Error:              &EvalError{Code: code, Message: message, Function: function},
			EvaluatorVersion:   EvaluatorVersion,
			FunctionSetVersion: FunctionSetVersion,
		}
		res.Digest = digestSemantic(res.Decision, nil, res.Matched, res.Error)
		return res, res.Error
	}

	if len(source) > e.config.MaxSourceBytes {
		return fail(CodeLimitSource, fmt.Sprintf("source %d bytes exceeds %d", len(source), e.config.MaxSourceBytes), "")
	}
	if strings.TrimSpace(source) == "" {
		return fail(CodeParse, "empty rule", "")
	}
	if _, err := scanDepth(source, e.config.MaxDepth); err != nil {
		return fail(CodeLimitDepth, err.Error(), "")
	}
	ast, err := lexer.Lex(source)
	if err != nil {
		return fail(CodeParse, err.Error(), "")
	}
	if err := checkTreeShape(ast, e.config.MaxNodes, e.config.MaxDepth); err != nil {
		return fail(limitCode(err), err.Error(), "")
	}
	binding, err := prepareSnapshot(snapshot, e.config)
	if err != nil {
		var snapErr *snapshotError
		if errors.As(err, &snapErr) {
			return fail(CodeSnapshotInvalid, snapErr.Message, "")
		}
		return fail(limitCode(err), err.Error(), "")
	}

	depth := e.config.MaxDepth
	steps := e.config.MaxSteps
	interp, err := interpreter.NewInterpreter()
	if err != nil {
		return fail(CodeEval, err.Error(), "")
	}
	// The fixed set replaces the builtins entirely. Registration goes
	// through the public API so every signature is sanitized exactly
	// as the dispatch walker expects.
	if err := interp.RemoveAllFunctions(); err != nil {
		return fail(CodeEval, err.Error(), "")
	}
	if err := interp.RegisterFunction(fixedSet(rec)...); err != nil {
		return fail(CodeEval, err.Error(), "")
	}
	interp.Binding = binding
	interp.Context = ctx
	interp.MaxRecursiveLevel = &depth
	interp.MaxSteps = &steps
	if err := interp.Evaluate(ast); err != nil {
		mapped := mapInterpreterError(err)
		mapped.Function = lastFailedFunction(rec)
		res := &Result{
			Decision:           "",
			Matched:            rec.matched(),
			Error:              mapped,
			EvaluatorVersion:   EvaluatorVersion,
			FunctionSetVersion: FunctionSetVersion,
		}
		res.Digest = digestSemantic(res.Decision, nil, res.Matched, res.Error)
		return res, res.Error
	}

	switch {
	case ast.IsBool():
		// decided below
	case ast.IsMissing():
		// indeterminate below
	case ast.IsNull():
		// indeterminate below; the Null value is preserved verbatim
	default:
		return fail(CodeResultType, fmt.Sprintf("rule decided %s, want a boolean, null or missing value", ast.Kind.String()), "")
	}
	decision := DecisionFalse
	if ast.IsBool() && ast.Bool {
		decision = DecisionTrue
	} else if ast.IsMissing() || ast.IsNull() {
		decision = DecisionIndeterminate
	}
	valueBytes, err := token.CanonicalJSON(ast)
	if err != nil {
		return fail(CodeEval, err.Error(), "")
	}
	if len(valueBytes) > e.config.MaxOutputBytes {
		res := &Result{
			Decision:           "",
			Matched:            rec.matched(),
			Error:              &EvalError{Code: CodeLimitOutput, Message: fmt.Sprintf("output %d bytes exceeds %d", len(valueBytes), e.config.MaxOutputBytes)},
			EvaluatorVersion:   EvaluatorVersion,
			FunctionSetVersion: FunctionSetVersion,
		}
		res.Digest = digestSemantic(res.Decision, nil, res.Matched, res.Error)
		return res, res.Error
	}
	matched := rec.matched()
	res := &Result{
		Decision:           decision,
		Value:              ast,
		Matched:            matched,
		EvaluatorVersion:   EvaluatorVersion,
		FunctionSetVersion: FunctionSetVersion,
	}
	res.Digest = digestSemantic(decision, valueBytes, matched, nil)
	return res, nil
}

// lastFailedFunction recovers the innermost failing call from the trace.
func lastFailedFunction(rec *recorder) string {
	for i := len(rec.entries) - 1; i >= 0; i-- {
		entry := rec.entries[i]
		if idx := strings.Index(entry, " => error: "); idx >= 0 {
			call := entry[:idx]
			call = strings.TrimPrefix(call, "(")
			if sp := strings.IndexAny(call, " )"); sp >= 0 {
				return call[:sp]
			}
			return call
		}
	}
	return ""
}

// scanDepth measures paren nesting outside ' and " strings (backslash
// escapes honored), matching the lexer's string handling. It only ever
// overcounts depth, never undercounts.
func scanDepth(source string, maxDepth int) (int, error) {
	depth := 0
	peak := 0
	var quote byte
	escaped := false
	for i := 0; i < len(source); i++ {
		c := source[i]
		if quote != 0 {
			switch {
			case escaped:
				escaped = false
			case c == '\\':
				escaped = true
			case c == quote:
				quote = 0
			}
			continue
		}
		switch c {
		case '"', '\'':
			quote = c
		case '(':
			depth++
			if depth > peak {
				peak = depth
			}
			if depth > maxDepth {
				return peak, fmt.Errorf("nesting depth %d exceeds %d", depth, maxDepth)
			}
		case ')':
			if depth > 0 {
				depth--
			}
		}
	}
	return peak, nil
}

// treeNode is one frame of the iterative tree walk.
type treeNode struct {
	token *token.TaToken
	depth int
}

// checkTreeShape enforces node-count and depth constraints on a parsed
// expression iteratively so hostile inputs cannot exhaust the stack.
func checkTreeShape(root *token.TaToken, maxNodes, maxDepth int) error {
	return walkTree(root, maxNodes, maxDepth, true)
}

// walkTree validates shape; allowToken decides whether Token-kind nodes
// are accepted (parsed rules) or rejected (snapshots).
func walkTree(root *token.TaToken, maxNodes, maxDepth int, allowToken bool) error {
	if root == nil {
		return nil
	}
	count := 0
	stack := []treeNode{{token: root, depth: 1}}
	for len(stack) > 0 {
		frame := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		count++
		if count > maxNodes {
			return &limitError{Kind: CodeLimitNodes, Message: fmt.Sprintf("node count exceeds %d", maxNodes)}
		}
		if frame.depth > maxDepth {
			return &limitError{Kind: CodeLimitDepth, Message: fmt.Sprintf("depth %d exceeds %d", frame.depth, maxDepth)}
		}
		if frame.token.Kind == token.Token && !allowToken {
			return &snapshotError{Message: "snapshot must not contain executable blocks"}
		}
		for _, child := range frame.token.Children {
			if child == nil {
				return &snapshotError{Message: "nil child in token tree"}
			}
			stack = append(stack, treeNode{token: child, depth: frame.depth + 1})
		}
	}
	return nil
}

type limitError struct {
	Kind    string
	Message string
}

func (e *limitError) Error() string { return e.Message }

// limitCode maps shape violations to their truthful code. Anything
// unexpected (for example a nil child on the AST path) is an internal
// evaluation error, never a mislabeled limit.
func limitCode(err error) string {
	var limit *limitError
	if errors.As(err, &limit) {
		return limit.Kind
	}
	return CodeEval
}

type snapshotError struct {
	Message string
}

func (e *snapshotError) Error() string { return e.Message }

// prepareSnapshot validates a snapshot and returns a detached copy with
// sorted map keys, so evaluation can neither mutate the caller's data
// nor observe non-deterministic key order.
func prepareSnapshot(snapshot *token.TaToken, config Config) (*token.TaToken, error) {
	if snapshot == nil {
		return token.NewMap(map[string]*token.TaToken{}), nil
	}
	if !snapshot.IsMap() {
		return nil, &snapshotError{Message: "snapshot must be a map"}
	}
	if err := walkTree(snapshot, config.MaxNodes, config.MaxDepth, false); err != nil {
		var snapErr *snapshotError
		if errors.As(err, &snapErr) {
			return nil, snapErr
		}
		return nil, err
	}
	if err := checkSnapshotStrings(snapshot, config.MaxStringBytes); err != nil {
		return nil, err
	}
	return copySorted(snapshot), nil
}

func checkSnapshotStrings(root *token.TaToken, max int) error {
	stack := []*token.TaToken{root}
	for len(stack) > 0 {
		node := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if node.IsString() && len(node.String) > max {
			return &snapshotError{Message: fmt.Sprintf("snapshot string %d bytes exceeds %d", len(node.String), max)}
		}
		if node.IsMissing() && len(node.MissingReason) > max {
			return &snapshotError{Message: "snapshot missing reason exceeds string limit"}
		}
		stack = append(stack, node.Children...)
	}
	return nil
}

// copySorted deep-copies a validated (depth-bounded) token, sorting map
// keys so every downstream rendering is deterministic.
func copySorted(src *token.TaToken) *token.TaToken {
	dst := &token.TaToken{
		String:        src.String,
		Decimal:       src.Decimal,
		Bool:          src.Bool,
		Time:          src.Time,
		Kind:          src.Kind,
		MissingReason: src.MissingReason,
	}
	if src.Kind == token.Map {
		keys := make([]string, len(src.Keys))
		copy(keys, src.Keys)
		sort.Strings(keys)
		dst.Keys = keys
		dst.Children = make([]*token.TaToken, 0, len(keys))
		for _, key := range keys {
			dst.Children = append(dst.Children, copySorted(src.MapItem(key)))
		}
		return dst
	}
	dst.Children = make([]*token.TaToken, len(src.Children))
	for i, child := range src.Children {
		dst.Children[i] = copySorted(child)
	}
	if src.Keys != nil {
		dst.Keys = append([]string(nil), src.Keys...)
	}
	return dst
}

// digestSemantic identifies the semantic output: decision, canonical
// value, matched trace, structured error and versions. It never covers
// timestamps because none are present.
func digestSemantic(decision Decision, valueJSON []byte, matched []string, evalErr *EvalError) string {
	doc := map[string]interface{}{
		"decision":          string(decision),
		"value":             json.RawMessage(nullIfEmpty(valueJSON)),
		"matched":           matched,
		"evaluator_version": EvaluatorVersion,
		"function_set":      FunctionSetVersion,
	}
	if evalErr != nil {
		doc["error"] = map[string]interface{}{
			"code":     evalErr.Code,
			"function": evalErr.Function,
		}
	} else {
		doc["error"] = nil
	}
	raw, err := json.Marshal(doc)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func nullIfEmpty(b []byte) []byte {
	if len(b) == 0 {
		return []byte("null")
	}
	return b
}
