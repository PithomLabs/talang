package string

import "github.com/PithomLabs/talang/interpreter"

func AllOperations() []interpreter.TaFunction {
	return []interpreter.TaFunction{
		Add,
		Concat,
		Contains,
		NotContains,
		StartsWith,
		EndsWith,
		Regexp,
		LastName,
		FirstName,
	}
}
