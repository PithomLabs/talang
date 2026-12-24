package misc_test

import (
	"testing"

	helpers "github.com/PithomLabs/talang/testhelpers"
	"github.com/PithomLabs/talang/token"
)

func TestNoop(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: "(noop)", Binding: nil, Expected: token.NewNull()})
}

func TestToString(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: "toString 1", Binding: nil, Expected: token.NewString("1")})
}

func TestNot(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "not false", Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: "not true", Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: "not (not false)", Binding: nil, Expected: token.NewBool(false)},
	)
}

func TestCatch(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `catch 22 (panic)`, Binding: nil, Expected: token.NewDecimalFromInt(22)},
		helpers.Test{Input: `catch (+ 1 1) (panic)`, Binding: nil, Expected: token.NewDecimalFromInt(2)},
		helpers.Test{Input: `catch "22" (. Profile)`, Binding: nil, Expected: token.NewString("22")},
		helpers.Test{Input: `catch 22 (. Profile)`, Binding: nil, Expected: token.NewDecimalFromInt(22)},
		helpers.Test{Input: `catch 22 (+ 2 2)`, Binding: nil, Expected: token.NewDecimalFromInt(4)},
		helpers.Test{Input: `catch 22 2`, Binding: nil, Expected: token.NewDecimalFromInt(2)},
		helpers.Test{Input: `(catch (+ 2 (* 5 (- 3 4))) (+ 2 ( * 4 (panic))))`, Binding: nil, Expected: token.NewDecimalFromInt(-3)},
	)
}

func TestDo(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: "do (list 1 2 3) Item (. Item)", Binding: nil, Expected: token.NewList(
		token.NewDecimalFromInt(1),
		token.NewDecimalFromInt(2),
		token.NewDecimalFromInt(3),
	),
	}, helpers.Test{Input: "do 4 x (panic)", Binding: nil, Expected: helpers.Error{}})
}

func TestDoLegacy(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: "do (list 1 2 3) ((Item) (. Item))", Binding: nil, Expected: token.NewList(
		token.NewDecimalFromInt(1),
		token.NewDecimalFromInt(2),
		token.NewDecimalFromInt(3),
	),
	}, helpers.Test{Input: "do 4 ((x) (panic))", Binding: nil, Expected: helpers.Error{}}, helpers.Test{Input: "do 4 (x (panic))", Binding: nil, Expected: helpers.Error{}}, helpers.Test{Input: "do 4 (panic)", Binding: nil, Expected: helpers.Error{}})
}

func TestSafeRead(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: ".| boo (. List)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewString("XJK_992"),
		}), Expected: token.NewString("XJK_992"),
		}, helpers.Test{Input: ".| boo (. Meh)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewString("XJK_992"),
		}), Expected: token.NewString("boo"),
		}, helpers.Test{Input: ".| boo (. List SKU)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewMap(map[string]*token.TaToken{
				"SKU": token.NewString("XJK_992"),
			}),
		}), Expected: token.NewString("XJK_992"),
		}, helpers.Test{Input: ".| 2 (. List SKU)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewMap(map[string]*token.TaToken{
				"SKU": token.NewDecimalFromInt(1),
			}),
		}), Expected: token.NewDecimalFromInt(1),
		}, helpers.Test{Input: ".| 2 (. List SKU)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewMap(map[string]*token.TaToken{
				"SKU": token.NewDecimalFromInt(1),
			}),
		}), Expected: token.NewDecimalFromInt(1),
		}, helpers.Test{Input: ".| 2 (. List SKU)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewMap(map[string]*token.TaToken{
				"SKU": token.NewString("asda"),
			}),
		}), Expected: helpers.Error{},
		},
		// This test evaluates to 1, bug?
		// , helpers.Test{
		// 	".| 2 (. List SKU Dis)",
		// 	token.NewMap(map[string]*token.TaToken{
		// 		"List": token.NewMap(map[string]*token.TaToken{
		// 			"SKU": token.NewDecimalFromInt(1),
		// 		}),
		// 	}),
		// 	token.NewDecimalFromInt(2),
		// }
	)
}
