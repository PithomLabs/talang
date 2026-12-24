package string_test

import (
	"testing"

	"github.com/PithomLabs/talang/lexer"
	helpers "github.com/PithomLabs/talang/testhelpers"
	"github.com/PithomLabs/talang/token"
)

func TestAdd(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `+ "Hello World" " and " Universe`, Binding: nil, Expected: token.NewString("Hello World and Universe")})
}

func TestContains(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `contains "Hello"`, Binding: nil, Expected: lexer.MustLex(`contains "Hello"`)},
		helpers.Test{Input: `contains "Hello World" Universe`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `contains "Hello World" Hello Universe`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `contains "Hello World" Hello World`, Binding: nil, Expected: token.NewBool(true)},
	)
}

func TestNotContains(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `notContains "Hello"`, Binding: nil, Expected: lexer.MustLex(`notContains "Hello"`)},
		helpers.Test{Input: `notContains "Hello World" Universe`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `notContains "Hello World" Hello Universe`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `notContains "Hello World" Hello World`, Binding: nil, Expected: token.NewBool(false)},
	)
}

func TestStartsWith(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `startsWith "Hello"`, Binding: nil, Expected: lexer.MustLex(`startsWith "Hello"`)},
		helpers.Test{Input: `startsWith "Hello World" Bye`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `startsWith "Hello World" Hello Bye`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `startsWith "Hello World" Hello Hell`, Binding: nil, Expected: token.NewBool(true)},
	)
}

func TestEndsWith(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `endsWith "Hello"`, Binding: nil, Expected: lexer.MustLex(`endsWith "Hello"`)},
		helpers.Test{Input: `endsWith "Hello World" Universe`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `endsWith "Hello World" World Universe`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `endsWith "Hello World" World ld`, Binding: nil, Expected: token.NewBool(true)},
	)
}

func TestRegexp(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `~ "Hello"`, Binding: nil, Expected: lexer.MustLex(`~ "Hello"`)},
		helpers.Test{Input: `~ [a foo`, Binding: nil, Expected: &helpers.Error{}},
		helpers.Test{Input: `~ ^foo foobar`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `~ ^foo$ foobar`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `~ "^Hello\s\w+" "Hello World" "Hello Universe"`, Binding: nil, Expected: token.NewBool(true)},
	)
}

func TestLastName(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `lastName "Hello Mr Mock"`, Binding: nil, Expected: token.NewString("Mock")}, helpers.Test{Input: `lastName "Bond"`, Binding: nil, Expected: token.NewString("Bond")},
	)
}

func TestFirstName(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `firstName "Hello Mr Mock"`, Binding: nil, Expected: token.NewString("Hello")}, helpers.Test{Input: `firstName "Bond"`, Binding: nil, Expected: token.NewString("Bond")},
	)
}
