package cmp

import "github.com/PithomLabs/talang/interpreter"

func AllOperations() []interpreter.TaFunction {
	return []interpreter.TaFunction{
		Equal,
		NotEqual,
		GreaterThanDecimal,
		GreaterThanTime,
		LessThanDecimal,
		LessThanTime,
		GreaterThanOrEqualDecimal,
		GreaterThanOrEqualTime,
		LessThanOrEqualDecimal,
		LessThanOrEqualTime,
		BetweenDecimal,
		BetweenTime,
		Or,
		And,
	}
}
