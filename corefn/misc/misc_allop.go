package misc

import "github.com/PithomLabs/talang/interpreter"

func AllOperations() []interpreter.TaFunction {
	return []interpreter.TaFunction{
		Noop,
		ToString,
		Not,
		Catch,
		Do,
		DoLegacy,
		SafeRead,
	}
}
