package mapping_test

import (
	"testing"

	helpers "github.com/PithomLabs/talang/testhelpers"
	"github.com/PithomLabs/talang/token"
)

func TestKV(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "kv (Key1 Value1) (Key2 Value2)", Binding: nil, Expected: token.NewMap(map[string]*token.TaToken{
			"Key1": token.NewString("Value1"),
			"Key2": token.NewString("Value2"),
		}),
		},
		helpers.Test{Input: "kv (Key1 Value1) (Key2 (list Value2 Value3))", Binding: nil, Expected: token.NewMap(map[string]*token.TaToken{
			"Key1": token.NewString("Value1"),
			"Key2": token.NewList(token.NewString("Value2"), token.NewString("Value3")),
		}),
		},
		helpers.Test{Input: "kv (Key1 Value1) (Key2 Value2 Value3)", Binding: nil, Expected: &helpers.Error{}},
		helpers.Test{Input: "kv (Key1 (+ 1 2))", Binding: nil, Expected: token.NewMap(map[string]*token.TaToken{
			"Key1": token.NewDecimalFromInt(3),
		}),
		},
		helpers.Test{Input: "kv (Key1 (kv (SubKey Value)))", Binding: nil, Expected: token.NewMap(map[string]*token.TaToken{
			"Key1": token.NewMap(map[string]*token.TaToken{
				"SubKey": token.NewString("Value"),
			}),
		}),
		},
		helpers.Test{Input: "kv (Key1 (panic))", Binding: nil, Expected: &helpers.Error{}},
	)
}
