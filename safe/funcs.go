package safe

import (
	"fmt"
	"strings"

	"github.com/PithomLabs/talang/interpreter"
	"github.com/PithomLabs/talang/token"
	"github.com/talon-one/decimal"
)

// maxEntryChars bounds one recorded call or outcome string.
const maxEntryChars = 256

// recorder collects the bounded call trace of one evaluation.
type recorder struct {
	entries []string
	dropped int
	max     int
}

func (r *recorder) record(call, outcome string) {
	if len(r.entries) >= r.max {
		r.dropped++
		return
	}
	r.entries = append(r.entries, truncate(call, maxEntryChars)+" => "+truncate(outcome, maxEntryChars))
}

func (r *recorder) matched() []string {
	out := make([]string, len(r.entries), len(r.entries)+1)
	copy(out, r.entries)
	if r.dropped > 0 {
		out = append(out, fmt.Sprintf("[%d further entries truncated]", r.dropped))
	}
	return out
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "[truncated]"
}

func formatCall(name string, args []*token.TaToken) string {
	var b strings.Builder
	b.WriteString("(")
	b.WriteString(name)
	for _, arg := range args {
		b.WriteString(" ")
		b.WriteString(arg.Stringify())
	}
	b.WriteString(")")
	return b.String()
}

// nullMode selects how a wrapped function treats Missing and Null
// arguments before its own logic runs.
type nullMode int

const (
	// modeStrict propagates Missing unchanged and converts any Null
	// argument to a Missing value that names the function.
	modeStrict nullMode = iota
	// modeKleene converts Null arguments to Missing and lets the
	// function implement three-valued logic itself.
	modeKleene
	// modeInspect passes every argument through untouched for
	// functions that examine presence themselves.
	modeInspect
)

// wrap adapts one function to the safe profile: its signature is
// widened to admit Missing and Null (concrete mismatches still fail
// matching and surface as type errors), its result may be Missing,
// and every call and outcome is recorded.
func wrap(name string, fn interpreter.TaFunction, rec *recorder, mode nullMode) interpreter.TaFunction {
	widened := make([]token.Kind, len(fn.CommonSignature.Arguments))
	for i, kind := range fn.CommonSignature.Arguments {
		widened[i] = kind | token.Missing | token.Null
	}
	out := fn
	out.CommonSignature.Arguments = widened
	out.CommonSignature.Returns |= token.Missing
	inner := fn.Func
	out.Func = func(interp *interpreter.Interpreter, callArgs ...*token.TaToken) (*token.TaToken, error) {
		call := formatCall(name, callArgs)
		work := callArgs
		switch mode {
		case modeStrict:
			for _, arg := range work {
				if arg.IsMissing() {
					rec.record(call, arg.Stringify())
					return arg, nil
				}
			}
			for _, arg := range work {
				if arg.IsNull() {
					missing := token.NewMissing("null operand to " + name)
					rec.record(call, missing.Stringify())
					return missing, nil
				}
			}
		case modeKleene:
			work = make([]*token.TaToken, len(callArgs))
			for i, arg := range callArgs {
				if arg.IsNull() {
					work[i] = token.NewMissing("null operand to " + name)
				} else {
					work[i] = arg
				}
			}
		case modeInspect:
		}
		res, err := inner(interp, work...)
		if err != nil {
			rec.record(call, "error: "+err.Error())
			return nil, err
		}
		rec.record(call, res.Stringify())
		return res, nil
	}
	return out
}

// kleeneValue is the domain the Kleene connectives accept.
var kleeneValue = token.Boolean | token.Missing | token.Null

var kleeneAnd = interpreter.TaFunction{
	CommonSignature: interpreter.CommonSignature{
		Name:        "and",
		IsVariadic:  true,
		Arguments:   []token.Kind{kleeneValue, kleeneValue, kleeneValue},
		Returns:     token.Boolean,
		Description: "Kleene conjunction: false wins, else missing wins, else true",
	},
	Func: func(_ *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		for _, arg := range args {
			if arg.IsBool() && !arg.Bool {
				return token.NewBool(false), nil
			}
		}
		for _, arg := range args {
			if arg.IsMissing() {
				return arg, nil
			}
			if !arg.IsBool() {
				return nil, fmt.Errorf("and: unexpected %s argument", arg.Kind.String())
			}
		}
		return token.NewBool(true), nil
	},
}

var kleeneOr = interpreter.TaFunction{
	CommonSignature: interpreter.CommonSignature{
		Name:        "or",
		IsVariadic:  true,
		Arguments:   []token.Kind{kleeneValue, kleeneValue, kleeneValue},
		Returns:     token.Boolean,
		Description: "Kleene disjunction: true wins, else missing wins, else false",
	},
	Func: func(_ *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		for _, arg := range args {
			if arg.IsBool() && arg.Bool {
				return token.NewBool(true), nil
			}
		}
		for _, arg := range args {
			if arg.IsMissing() {
				return arg, nil
			}
			if !arg.IsBool() {
				return nil, fmt.Errorf("or: unexpected %s argument", arg.Kind.String())
			}
		}
		return token.NewBool(false), nil
	},
}

var kleeneNot = interpreter.TaFunction{
	CommonSignature: interpreter.CommonSignature{
		Name:        "not",
		Arguments:   []token.Kind{kleeneValue},
		Returns:     token.Boolean,
		Description: "Kleene negation: missing stays missing",
	},
	Func: func(_ *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		arg := args[0]
		if arg.IsMissing() {
			return arg, nil
		}
		if !arg.IsBool() {
			return nil, fmt.Errorf("not: unexpected %s argument", arg.Kind.String())
		}
		return token.NewBool(!arg.Bool), nil
	},
}

// typeMismatchError marks a same-signature kind mismatch (for example
// comparing a Decimal with a String) so it maps to CodeType instead of
// the generic evaluation code.
type typeMismatchError struct {
	msg string
}

func (e *typeMismatchError) Error() string { return e.msg }

func compareEqual(kind token.Kind, first *token.TaToken, args []*token.TaToken) (bool, error) {
	for _, arg := range args {
		if arg.Kind != kind {
			return false, &typeMismatchError{msg: fmt.Sprintf("type mismatch: %s against %s", kind.String(), arg.Kind.String())}
		}
		var same bool
		switch kind {
		case token.Decimal:
			same = first.Decimal.Equals(arg.Decimal)
		case token.String:
			same = first.String == arg.String
		case token.Boolean:
			same = first.Bool == arg.Bool
		case token.Time:
			same = first.Time.Equal(arg.Time)
		default:
			return false, &typeMismatchError{msg: fmt.Sprintf("cannot compare %s values", kind.String())}
		}
		if !same {
			return false, nil
		}
	}
	return true, nil
}

var strictEqual = interpreter.TaFunction{
	CommonSignature: interpreter.CommonSignature{
		Name:        "=",
		IsVariadic:  true,
		Arguments:   []token.Kind{token.Atom, token.Atom, token.Atom},
		Returns:     token.Boolean,
		Description: "Strict same-domain equality; cross-domain is a type error",
	},
	Func: func(_ *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		same, err := compareEqual(args[0].Kind, args[0], args[1:])
		if err != nil {
			return nil, err
		}
		return token.NewBool(same), nil
	},
}

var strictNotEqual = interpreter.TaFunction{
	CommonSignature: interpreter.CommonSignature{
		Name:        "!=",
		IsVariadic:  true,
		Arguments:   []token.Kind{token.Atom, token.Atom, token.Atom},
		Returns:     token.Boolean,
		Description: "Strict same-domain inequality; cross-domain is a type error",
	},
	Func: func(_ *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		same, err := compareEqual(args[0].Kind, args[0], args[1:])
		if err != nil {
			return nil, err
		}
		return token.NewBool(!same), nil
	},
}

var safeExists = interpreter.TaFunction{
	CommonSignature: interpreter.CommonSignature{
		Name: "exists",
		Arguments: []token.Kind{
			token.Atom | token.Collection | token.Missing | token.Null,
		},
		Returns:     token.Boolean,
		Description: "Presence check: false only for Missing; explicit null counts as present",
	},
	Func: func(_ *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		return token.NewBool(!args[0].IsMissing()), nil
	},
}

var safeIsEmpty = interpreter.TaFunction{
	CommonSignature: interpreter.CommonSignature{
		Name: "isEmpty",
		Arguments: []token.Kind{
			token.String | token.List | token.Missing | token.Null,
		},
		Returns:     token.Boolean,
		Description: "Emptiness check over strings and lists; Missing stays missing, null is empty",
	},
	Func: func(_ *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		arg := args[0]
		switch {
		case arg.IsMissing():
			return arg, nil
		case arg.IsNull():
			return token.NewBool(true), nil
		case arg.IsString():
			return token.NewBool(len(arg.String) == 0), nil
		case arg.IsList():
			return token.NewBool(len(arg.Children) == 0), nil
		default:
			return nil, &typeMismatchError{msg: fmt.Sprintf("isEmpty: cannot test %s", arg.Kind.String())}
		}
	},
}

var safeSum = interpreter.TaFunction{
	CommonSignature: interpreter.CommonSignature{
		Name:        "sum",
		Arguments:   []token.Kind{token.List},
		Returns:     token.Decimal,
		Description: "Total a list of decimals; a Missing element yields Missing",
	},
	Func: func(_ *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		total := decimal.NewFromInt(0)
		for _, item := range args[0].Children {
			if item.IsMissing() {
				return item, nil
			}
			if !item.IsDecimal() {
				return nil, fmt.Errorf("sum: non-decimal element (%s)", item.Kind.String())
			}
			total = total.Add(item.Decimal)
		}
		return token.NewDecimal(total), nil
	},
}

var safeConcat = interpreter.TaFunction{
	CommonSignature: interpreter.CommonSignature{
		Name:        "concat",
		IsVariadic:  true,
		Arguments:   []token.Kind{token.String, token.String, token.String},
		Returns:     token.String,
		Description: "Join strings; the legacy concat aliases numeric addition and is not adopted",
	},
	Func: func(_ *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		var b strings.Builder
		for _, arg := range args {
			b.WriteString(arg.String)
		}
		return token.NewString(b.String()), nil
	},
}

var safeResolve = interpreter.TaFunction{
	CommonSignature: interpreter.CommonSignature{
		Name:        ".",
		IsVariadic:  true,
		Arguments:   []token.Kind{token.String, token.String, token.String},
		Returns:     token.Any,
		Description: "Resolve a snapshot path; absent keys yield Missing, never an error",
	},
	Func: func(interp *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		current := interp.Binding
		if current == nil {
			current = token.NewMap(map[string]*token.TaToken{})
		}
		path := make([]string, 0, len(args))
		for _, seg := range args {
			path = append(path, seg.String)
			dotted := strings.Join(path, ".")
			if current == nil || !current.IsMap() {
				return nil, fmt.Errorf("path %q traverses a non-map value", dotted)
			}
			var next *token.TaToken
			for i, key := range current.Keys {
				if key == seg.String && i < len(current.Children) {
					next = current.Children[i]
					break
				}
			}
			if next == nil {
				return token.NewMissing("no such attribute: " + dotted), nil
			}
			current = next
		}
		return current, nil
	},
}

// fixedDef is one fixed-set entry: the registered name, the function
// and how Missing/Null arguments are treated.
type fixedDef struct {
	name string
	fn   interpreter.TaFunction
	mode nullMode
}

// fixedDefinitions is the single source of truth for the fixed function
// set, shared by registry assembly and error classification.
func fixedDefinitions() []fixedDef {
	defs := []fixedDef{
		{name: "and", fn: kleeneAnd, mode: modeKleene},
		{name: "or", fn: kleeneOr, mode: modeKleene},
		{name: "not", fn: kleeneNot, mode: modeKleene},
		{name: "=", fn: strictEqual, mode: modeStrict},
		{name: "!=", fn: strictNotEqual, mode: modeStrict},
		{name: ".", fn: safeResolve, mode: modeStrict},
		{name: "exists", fn: safeExists, mode: modeInspect},
		{name: "isEmpty", fn: safeIsEmpty, mode: modeInspect},
		{name: "sum", fn: safeSum, mode: modeStrict},
		{name: "concat", fn: safeConcat, mode: modeStrict},
	}
	return append(defs, reuseDefinitions()...)
}

// fixedSet assembles the evaluator's private registry. Every function is
// wrapped for Missing propagation and call tracing; nothing is shared
// between evaluations.
func fixedSet(rec *recorder) []interpreter.TaFunction {
	defs := fixedDefinitions()
	set := make([]interpreter.TaFunction, 0, len(defs))
	for _, def := range defs {
		set = append(set, wrap(def.name, def.fn, rec, def.mode))
	}
	return set
}

// fixedNames returns the registered function names for error
// classification: a failed call naming a registered function is a type
// error, anything else is an unknown function. Names are lowercased to
// match the dispatch walker's case-insensitive comparison.
func fixedNames() map[string]bool {
	names := make(map[string]bool)
	for _, def := range fixedDefinitions() {
		names[strings.ToLower(def.name)] = true
	}
	return names
}
