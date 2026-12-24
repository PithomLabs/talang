package safe

import (
	"fmt"

	cmpfn "github.com/PithomLabs/talang/corefn/cmp"
	listfn "github.com/PithomLabs/talang/corefn/list"
	mathfn "github.com/PithomLabs/talang/corefn/math"
	"github.com/PithomLabs/talang/interpreter"
	"github.com/PithomLabs/talang/token"
	"github.com/talon-one/decimal"
)

// guardNonZeroDivisor rejects zero divisors before the wrapped division
// or modulo runs: the decimal library would otherwise produce infinities.
func guardNonZeroDivisor(name string, fn interpreter.TaFunction) interpreter.TaFunction {
	out := fn
	inner := fn.Func
	zero := decimal.NewFromInt(0)
	out.Func = func(interp *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		for _, arg := range args[1:] {
			if arg.IsDecimal() && arg.Decimal.Cmp(zero) == 0 {
				return nil, fmt.Errorf("%s: division by zero", name)
			}
		}
		return inner(interp, args...)
	}
	return out
}

// guardDecimalElements enforces strict, total element semantics for
// decimal aggregations: a Missing element yields Missing, a
// non-decimal element is an evaluation error. The legacy functions
// silently skip non-decimals.
func guardDecimalElements(name string, fn interpreter.TaFunction) interpreter.TaFunction {
	out := fn
	inner := fn.Func
	out.Func = func(interp *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		for _, item := range args[0].Children {
			if item.IsMissing() {
				return item, nil
			}
			if !item.IsDecimal() {
				return nil, fmt.Errorf("%s: non-decimal element (%s)", name, item.Kind.String())
			}
		}
		return inner(interp, args...)
	}
	return out
}

// guardNonEmptyHead turns head-of-empty-list from a silent null into an
// explicit Missing value.
func guardNonEmptyHead(fn interpreter.TaFunction) interpreter.TaFunction {
	out := fn
	inner := fn.Func
	out.Func = func(interp *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
		if len(args[0].Children) == 0 {
			return token.NewMissing("empty list"), nil
		}
		return inner(interp, args...)
	}
	return out
}

// reuseDefinitions returns the fixed-set entries adopted from the
// audited core library. Every adoption is pure over its arguments: no
// binding access, no scope creation, no nested evaluation, no host calls.
func reuseDefinitions() []fixedDef {
	return []fixedDef{
		{name: ">", fn: cmpfn.GreaterThanDecimal, mode: modeStrict},
		{name: ">", fn: cmpfn.GreaterThanTime, mode: modeStrict},
		{name: "<", fn: cmpfn.LessThanDecimal, mode: modeStrict},
		{name: "<", fn: cmpfn.LessThanTime, mode: modeStrict},
		{name: ">=", fn: cmpfn.GreaterThanOrEqualDecimal, mode: modeStrict},
		{name: ">=", fn: cmpfn.GreaterThanOrEqualTime, mode: modeStrict},
		{name: "<=", fn: cmpfn.LessThanOrEqualDecimal, mode: modeStrict},
		{name: "<=", fn: cmpfn.LessThanOrEqualTime, mode: modeStrict},
		{name: "+", fn: mathfn.Add, mode: modeStrict},
		{name: "-", fn: mathfn.Sub, mode: modeStrict},
		{name: "*", fn: mathfn.Mul, mode: modeStrict},
		{name: "/", fn: guardNonZeroDivisor("/", mathfn.Div), mode: modeStrict},
		{name: "mod", fn: guardNonZeroDivisor("mod", mathfn.Mod), mode: modeStrict},
		{name: "count", fn: listfn.Count, mode: modeStrict},
		{name: "min", fn: guardDecimalElements("min", listfn.Min), mode: modeStrict},
		{name: "max", fn: guardDecimalElements("max", listfn.Max), mode: modeStrict},
		{name: "head", fn: guardNonEmptyHead(listfn.Head), mode: modeStrict},
		{name: "tail", fn: listfn.Tail, mode: modeStrict},
		{name: "item", fn: listfn.Item, mode: modeStrict},
	}
}
