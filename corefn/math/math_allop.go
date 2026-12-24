package math

import "github.com/PithomLabs/talang/interpreter"

func AllOperations() []interpreter.TaFunction {
	return []interpreter.TaFunction{
		Add,
		Sub,
		Mul,
		Div,
		Mod,
		Floor,
		Ceil,
	}
}
