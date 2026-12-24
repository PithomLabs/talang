package mapping

import "github.com/PithomLabs/talang/interpreter"

func AllOperations() []interpreter.TaFunction {
	return []interpreter.TaFunction{
		KV,
	}
}
