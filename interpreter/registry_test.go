package interpreter_test

import (
	"testing"

	"github.com/PithomLabs/talang/interpreter"
	"github.com/PithomLabs/talang/lexer"
	"github.com/PithomLabs/talang/token"
	"github.com/stretchr/testify/require"
)

// There is no ambient global function registry: registering a function
// on one interpreter must never affect another instance.
func TestFunctionRegistryIsPerInstance(t *testing.T) {
	first := interpreter.MustNewInterpreter()
	second := interpreter.MustNewInterpreter()

	require.NoError(t, first.RegisterFunction(interpreter.TaFunction{
		CommonSignature: interpreter.CommonSignature{
			Name:       "onlyOnFirst",
			IsVariadic: false,
			Arguments:  []token.Kind{},
			Returns:    token.String,
		},
		Func: func(interp *interpreter.Interpreter, args ...*token.TaToken) (*token.TaToken, error) {
			return token.NewString("first"), nil
		},
	}))

	self := &interpreter.TaFunction{CommonSignature: interpreter.CommonSignature{Name: "onlyOnFirst"}}
	require.NotNil(t, first.GetFunction(self))
	require.Nil(t, second.GetFunction(self))

	expr := lexer.MustLex("(onlyOnFirst)")
	require.NoError(t, first.Evaluate(expr))
	require.Error(t, second.Evaluate(lexer.MustLex("(onlyOnFirst)")))
}

// A bare interpreter carries only the builtin binding/template
// functions; the core library arrives only through explicit
// registration (see the root talang package constructors).
func TestBareInterpreterHasNoCoreLibrary(t *testing.T) {
	interp := interpreter.MustNewInterpreter()
	plus := &interpreter.TaFunction{CommonSignature: interpreter.CommonSignature{Name: "+"}}
	require.Nil(t, interp.GetFunction(plus))
	require.Error(t, interp.Evaluate(lexer.MustLex("(+ 1 2)")))
}
