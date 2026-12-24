package math_test

import (
	"testing"

	"github.com/PithomLabs/talang/lexer"
	"github.com/PithomLabs/talang/token"

	helpers "github.com/PithomLabs/talang/testhelpers"
)

func TestAdd(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "+ 1", Binding: nil, Expected: lexer.MustLex("+ 1")},
		helpers.Test{Input: "+ 1 2", Binding: nil, Expected: token.NewDecimalFromInt(3)},
		helpers.Test{Input: "+ 1.2 3.4", Binding: nil, Expected: token.NewDecimalFromString("4.6")},
		helpers.Test{Input: "+ 1.2 3.4 -5.6", Binding: nil, Expected: token.NewDecimalFromInt(-1)},
	)
}

func TestSub(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "- 1", Binding: nil, Expected: lexer.MustLex("- 1")},
		helpers.Test{Input: "- 1 2", Binding: nil, Expected: token.NewDecimalFromInt(-1)},
		helpers.Test{Input: "- 1.2 3.4", Binding: nil, Expected: token.NewDecimalFromString("-2.2")},
		helpers.Test{Input: "- 1.2 3.4 -5.6", Binding: nil, Expected: token.NewDecimalFromString("3.4")},
	)
}

func TestMul(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "* 1", Binding: nil, Expected: lexer.MustLex("* 1")},
		helpers.Test{Input: "* 1 2", Binding: nil, Expected: token.NewDecimalFromInt(2)},
		helpers.Test{Input: "* 1.2 3.4", Binding: nil, Expected: token.NewDecimalFromString("4.08")},
		helpers.Test{Input: "* 1.2 3.4 -5.6", Binding: nil, Expected: token.NewDecimalFromString("-22.848")},
	)
}

func TestDiv(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "/ 1", Binding: nil, Expected: lexer.MustLex("/ 1")},
		helpers.Test{Input: "/ 1 2", Binding: nil, Expected: token.NewDecimalFromString("0.5")},
		helpers.Test{Input: "/ 1.2 3.4", Binding: nil, Expected: token.NewDecimalFromString("0.3529411764705882")},
		helpers.Test{Input: "/ 1.2 3.4 -5.6", Binding: nil, Expected: token.NewDecimalFromString("-0.06302521008403361")},
	)
}

func TestMod(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "mod 1", Binding: nil, Expected: lexer.MustLex("mod 1")},
		helpers.Test{Input: "mod 2 1", Binding: nil, Expected: token.NewDecimalFromInt(0)},
		helpers.Test{Input: "mod 3 2", Binding: nil, Expected: token.NewDecimalFromInt(1)},
		helpers.Test{Input: "mod 4 3 2", Binding: nil, Expected: token.NewDecimalFromInt(1)},
	)
}

func TestFloor(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "floor 2", Binding: nil, Expected: token.NewDecimalFromInt(2)},
		helpers.Test{Input: "floor 2.4", Binding: nil, Expected: token.NewDecimalFromInt(2)},
		helpers.Test{Input: "floor 2.5", Binding: nil, Expected: token.NewDecimalFromInt(2)},
		helpers.Test{Input: "floor 2.9", Binding: nil, Expected: token.NewDecimalFromInt(2)},
		helpers.Test{Input: "floor -2.7", Binding: nil, Expected: token.NewDecimalFromInt(-3)},
		helpers.Test{Input: "floor -2", Binding: nil, Expected: token.NewDecimalFromInt(-2)},
	)
}

func TestCeil(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "ceil 2", Binding: nil, Expected: token.NewDecimalFromInt(2)},
		helpers.Test{Input: "ceil 2.4", Binding: nil, Expected: token.NewDecimalFromInt(3)},
		helpers.Test{Input: "ceil 2.5", Binding: nil, Expected: token.NewDecimalFromInt(3)},
		helpers.Test{Input: "ceil 2.9", Binding: nil, Expected: token.NewDecimalFromInt(3)},
		helpers.Test{Input: "ceil -2.7", Binding: nil, Expected: token.NewDecimalFromInt(-2)},
		helpers.Test{Input: "ceil -2", Binding: nil, Expected: token.NewDecimalFromInt(-2)},
	)
}
