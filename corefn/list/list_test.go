package list_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/PithomLabs/talang/interpreter"
	"github.com/PithomLabs/talang/lexer"

	helpers "github.com/PithomLabs/talang/testhelpers"
	"github.com/PithomLabs/talang/token"
)

func TestList(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "list Hello World", Binding: nil, Expected: token.NewList(token.NewString("Hello"), token.NewString("World"))},
		helpers.Test{Input: `list "Hello World" "Hello Universe"`, Binding: nil, Expected: token.NewList(token.NewString("Hello World"), token.NewString("Hello Universe"))},
	)
}

func TestHead(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "head (. List)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello"), token.NewString("World")),
		}), Expected: token.NewString("Hello"),
		},
		helpers.Test{Input: "head (. List)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello")),
		}), Expected: token.NewString("Hello"),
		},
		helpers.Test{Input: "head (. List)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(),
		}), Expected: token.NewNull(),
		},
	)
}

func TestTail(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "tail (. List)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello"), token.NewString("World")),
		}), Expected: token.NewList(token.NewString("World")),
		},
		helpers.Test{Input: "tail (. List)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello")),
		}), Expected: token.NewList(),
		},
		helpers.Test{Input: "tail (. List)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(),
		}), Expected: token.NewList(),
		},
	)
}

func TestDrop(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "drop (. List)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello"), token.NewString("World")),
		}), Expected: token.NewList(token.NewString("Hello")),
		},
		helpers.Test{Input: "drop (. List)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello")),
		}), Expected: token.NewList(),
		},
		helpers.Test{Input: "drop (. List)", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(),
		}), Expected: token.NewList(),
		},
	)
}

func TestItem(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: "item (. List) 0", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello"), token.NewString("World")),
		}), Expected: token.NewString("Hello"),
		},
		helpers.Test{Input: "item (. List) 1", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello"), token.NewString("World")),
		}), Expected: token.NewString("World"),
		},
		helpers.Test{Input: "item (. List) -1", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello"), token.NewString("World")),
		}), Expected: helpers.Error{},
		},
		helpers.Test{Input: "item (. List) 2", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello"), token.NewString("World")),
		}), Expected: helpers.Error{},
		},
		helpers.Test{Input: "item (. List) A", Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(token.NewString("Hello"), token.NewString("World")),
		}), Expected: lexer.MustLex("item (. List) A"),
		},
	)
}

func TestPush(t *testing.T) {
	interp := helpers.MustNewInterpreterWithLogger()
	interp.Binding = token.NewMap(map[string]*token.TaToken{
		"List": token.NewList(token.NewString("Hello"), token.NewString("World")),
	})
	require.NoError(t, interp.RegisterTemplate(interpreter.TaTemplate{
		CommonSignature: interpreter.CommonSignature{
			Name: "fn",
			Arguments: []token.Kind{
				token.String,
			},
			Returns: token.String,
		},
		Template: *lexer.MustLex(`(# 0)`),
	}))
	// check if the return value contains the appended data
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World and Universe)"), interp.MustLexAndEvaluate("(push (. List) and Universe)"))

	// check if the original list is still unmodified
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World)"), interp.Binding.MapItem("List"))

	// Push with a function inside
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World Alice)"), interp.MustLexAndEvaluate("(push (. List) (! fn Alice))"))

	// check if the original list is still unmodified
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World)"), interp.Binding.MapItem("List"))

	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World)"), interp.Binding.MapItem("List"))

	newList := interp.MustLexAndEvaluate("(push (. List) and)")

	interp.Binding.MapItem("List").Children[0] = token.NewString("Dude!")
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Dude! World)"), interp.Binding.MapItem("List"))
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World and)"), newList)
}

func TestAppend(t *testing.T) {
	interp := helpers.MustNewInterpreterWithLogger()
	interp.Binding = token.NewMap(map[string]*token.TaToken{
		"List": token.NewList(token.NewString("Hello"), token.NewString("World")),
	})
	require.NoError(t, interp.RegisterTemplate(interpreter.TaTemplate{
		CommonSignature: interpreter.CommonSignature{
			Name: "fn",
			Arguments: []token.Kind{
				token.String,
			},
			Returns: token.String,
		},
		Template: *lexer.MustLex(`(# 0)`),
	}))
	// check if the return value contains the appended data
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World and Universe)"), interp.MustLexAndEvaluate("(append (. List) and Universe)"))

	// check if the original list is still unmodified
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World)"), interp.Binding.MapItem("List"))

	// Push with a function inside
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World Alice)"), interp.MustLexAndEvaluate("(append (. List) (! fn Alice))"))

	// check if the original list is still unmodified
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World)"), interp.Binding.MapItem("List"))

	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World)"), interp.Binding.MapItem("List"))

	newList := interp.MustLexAndEvaluate("(append (. List) and)")

	interp.Binding.MapItem("List").Children[0] = token.NewString("Dude!")
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Dude! World)"), interp.Binding.MapItem("List"))
	require.EqualValues(t, interp.MustLexAndEvaluate("(list Hello World and)"), newList)
}

func TestMap(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `map (. List) x (+ (. x Name) " " (. x Surname))`, Binding: token.NewMap(map[string]*token.TaToken{
		"List": token.NewList(
			token.NewMap(map[string]*token.TaToken{
				"Name":    token.NewString("Joe"),
				"Surname": token.NewString("Doe"),
				"Id":      token.NewDecimalFromInt(0),
			}),
			token.NewMap(map[string]*token.TaToken{
				"Name":    token.NewString("Alice"),
				"Surname": token.NewString("Wonder"),
				"Id":      token.NewDecimalFromInt(1),
			}),
		),
	}), Expected: token.NewList(token.NewString("Joe Doe"), token.NewString("Alice Wonder")),
	})
}

func TestMapLegacy(t *testing.T) {
	helpers.RunTests(t, helpers.Test{Input: `map (. List) ((x) (+ (. x Name) " " (. x Surname)))`, Binding: token.NewMap(map[string]*token.TaToken{
		"List": token.NewList(
			token.NewMap(map[string]*token.TaToken{
				"Name":    token.NewString("Joe"),
				"Surname": token.NewString("Doe"),
				"Id":      token.NewDecimalFromInt(0),
			}),
			token.NewMap(map[string]*token.TaToken{
				"Name":    token.NewString("Alice"),
				"Surname": token.NewString("Wonder"),
				"Id":      token.NewDecimalFromInt(1),
			}),
		),
	}), Expected: token.NewList(token.NewString("Joe Doe"), token.NewString("Alice Wonder")),
	}, helpers.Test{Input: "map (list 1 2 3) (4)", Binding: nil, Expected: helpers.Error{}})
}

func TestSort(t *testing.T) {
	interp := helpers.MustNewInterpreterWithLogger()
	interp.Binding = token.NewMap(map[string]*token.TaToken{
		"List": token.NewList(
			token.NewString("World"),
			token.NewDecimalFromInt(2),
			token.NewString("Hello"),
			token.NewDecimalFromInt(1),
		),
	})
	require.EqualValues(t, token.NewList(token.NewDecimalFromInt(1), token.NewDecimalFromInt(2), token.NewString("Hello"), token.NewString("World")), interp.MustLexAndEvaluate("(sort (. List))"))

	// integrity check
	require.EqualValues(t, token.NewList(token.NewString("World"), token.NewDecimalFromInt(2), token.NewString("Hello"), token.NewDecimalFromInt(1)), interp.Get("List"))

	require.EqualValues(t, token.NewList(token.NewString("World"), token.NewString("Hello"), token.NewDecimalFromInt(2), token.NewDecimalFromInt(1)), interp.MustLexAndEvaluate("(sort (. List) true)"))

	// integrity check
	require.EqualValues(t, token.NewList(token.NewString("World"), token.NewDecimalFromInt(2), token.NewString("Hello"), token.NewDecimalFromInt(1)), interp.Get("List"))
}

func TestMin(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `min (list 100 4 3 10 6000 90 99)`, Binding: nil, Expected: token.NewDecimalFromInt(3)},
		helpers.Test{Input: `min (list 100 4 3 10 6000 Hello 90 99)`, Binding: nil, Expected: token.NewDecimalFromInt(3)},
		helpers.Test{Input: `min (list Hello World)`, Binding: nil, Expected: &helpers.Error{}},
	)
}

func TestMax(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `max (list 100 4 3 10 6000 90 99)`, Binding: nil, Expected: token.NewDecimalFromInt(6000)},
		helpers.Test{Input: `max (list 100 4 3 10 6000 Hello 90 99)`, Binding: nil, Expected: token.NewDecimalFromInt(6000)},
		helpers.Test{Input: `max (list Hello World)`, Binding: nil, Expected: &helpers.Error{}},
	)
}

func TestCount(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `count (list 1 2 3 4)`, Binding: nil, Expected: token.NewDecimalFromInt(4)},
		helpers.Test{Input: `count (list hola hola amigos)`, Binding: nil, Expected: token.NewDecimalFromInt(3)},
	)
}

func TestReverse(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `reverse (list 1 2 3 4)`, Binding: nil, Expected: token.NewList(
			token.NewDecimalFromInt(4),
			token.NewDecimalFromInt(3),
			token.NewDecimalFromInt(2),
			token.NewDecimalFromInt(1),
		),
		},
	)
}

func BenchmarkReverse(b *testing.B) {
	tests := []struct {
		input    string
		expected *token.TaToken
	}{
		{"(reverse (list 1 2 3 4))", token.NewList(
			token.NewDecimalFromInt(4),
			token.NewDecimalFromInt(3),
			token.NewDecimalFromInt(2),
			token.NewDecimalFromInt(1),
		)},
	}

	interp := helpers.MustNewInterpreter()

	for i := 0; i < b.N; i++ {
		for _, test := range tests {
			require.Equal(b, test.expected, interp.MustLexAndEvaluate(test.input))
		}
	}
}

func TestJoin(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `join (list hello world) -`, Binding: nil, Expected: token.NewString("hello-world")},
		helpers.Test{Input: `join (. lol) -`, Binding: token.NewMap(map[string]*token.TaToken{
			"lol": token.NewList(token.NewString("lol")),
		}), Expected: token.NewString("lol"),
		},
		helpers.Test{Input: `join (. lol) -`, Binding: token.NewMap(map[string]*token.TaToken{
			"lol": token.NewList(token.NewString("lo ll")),
		}), Expected: token.NewString("lo ll"),
		},
		helpers.Test{Input: `join (list lo        l) -`, Binding: nil, Expected: token.NewString("lo-l")},
		helpers.Test{Input: `join (list 1 2 3) -`, Binding: nil, Expected: helpers.Error{}},
		helpers.Test{Input: `join (list "1" "2" "3") -`, Binding: nil, Expected: token.NewString("1-2-3")},
	)
}

func TestSplit(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `split "1,2,3,a" ","`, Binding: nil, Expected: token.NewList(
			token.NewString("1"),
			token.NewString("2"),
			token.NewString("3"),
			token.NewString("a"),
		),
		},
	)
}
func TestIsEmpty(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `isEmpty (list hello world)`, Binding: nil, Expected: token.NewBool(false)}, helpers.Test{Input: `isEmpty (list)`, Binding: nil, Expected: token.NewBool(true)},
	)
}

func TestExists(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `exists (list hello world) Item (= (. Item) "hello")`, Binding: nil, Expected: token.NewBool(true)}, helpers.Test{Input: `exists (list hello world) Item (= (. Item) "world")`, Binding: nil, Expected: token.NewBool(true)}, helpers.Test{Input: `exists (list hello world) Item (= (. Item) "universes")`, Binding: nil, Expected: token.NewBool(false)}, helpers.Test{Input: `exists (list hello world) Item (+ (. Item) "world")`, Binding: nil, Expected: helpers.Error{}}, helpers.Test{Input: `exists (list hello world) Item (panic)`, Binding: nil, Expected: helpers.Error{}},
	)
}

func TestExistsLegacy(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `exists (list hello world) ((Item) (= (. Item) "hello"))`, Binding: nil, Expected: token.NewBool(true)}, helpers.Test{Input: `exists (list hello world) (panic)`, Binding: nil, Expected: helpers.Error{}},
	)
}

func TestSum(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `sum (. List) Item (. Item Price)`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(2),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(2),
				}),
			),
		}), Expected: token.NewDecimalFromInt(4),
		}, helpers.Test{Input: `sum (. List) Item (panic)`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(2),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(2),
				}),
			),
		}), Expected: helpers.Error{},
		}, helpers.Test{Input: `sum (. List) Item (. Item Price)`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewString("Hey"),
				}),
			),
		}), Expected: helpers.Error{},
		},
	)
}

func TestEvery(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `every (. List) Item (= (. Item Price) 1)`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(1),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(1),
				}),
			),
		}), Expected: token.NewBool(true),
		}, helpers.Test{Input: `every (. List) Item (= (. Item Price) 1)`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(2),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(1),
				}),
			),
		}), Expected: token.NewBool(false),
		}, helpers.Test{Input: `every (. List) Item (= (panic) 1)`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(2),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(1),
				}),
			),
		}), Expected: helpers.Error{},
		}, helpers.Test{Input: `every (. List) Item (= (. Item SKU) "XJK_992")`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"SKU": token.NewString("XJK_992"),
				}),
				token.NewMap(map[string]*token.TaToken{
					"SKU": token.NewString("XJK_992"),
				}),
			),
		}), Expected: token.NewBool(true),
		},
	)
}

func TestEveryLegacy(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `every (. List) ((Item) (= (. Item Price) 1))`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(1),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(1),
				}),
			),
		}), Expected: token.NewBool(true),
		}, helpers.Test{Input: `every (. List) ((Item) (= (. Item Price) 1))`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(2),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(1),
				}),
			),
		}), Expected: token.NewBool(false),
		}, helpers.Test{Input: `every (. List) (panic)`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(2),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Price": token.NewDecimalFromInt(1),
				}),
			),
		}), Expected: helpers.Error{},
		}, helpers.Test{Input: `every (. List) ((Item) (= (. Item SKU) "XJK_992"))`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"SKU": token.NewString("XJK_992"),
				}),
				token.NewMap(map[string]*token.TaToken{
					"SKU": token.NewString("XJK_992"),
				}),
			),
		}), Expected: token.NewBool(true),
		},
	)
}

func TestSortByNumber(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `sortByNumber (. List) ((Item) (. Item Price)) false`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Alex"),
					"Price": token.NewDecimalFromInt(26),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Gertrude"),
					"Price": token.NewDecimalFromInt(11),
				}),
			),
		}), Expected: token.NewList(
			token.NewMap(map[string]*token.TaToken{
				"Name":  token.NewString("Gertrude"),
				"Price": token.NewDecimalFromInt(11),
			}),
			token.NewMap(map[string]*token.TaToken{
				"Name":  token.NewString("Alex"),
				"Price": token.NewDecimalFromInt(26),
			}),
		),
		}, helpers.Test{Input: `sortByNumber (. List) ((Item) (. Item Price)) true`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Alex"),
					"Price": token.NewDecimalFromInt(26),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Gertrude"),
					"Price": token.NewDecimalFromInt(11),
				}),
			),
		}), Expected: token.NewList(
			token.NewMap(map[string]*token.TaToken{
				"Name":  token.NewString("Alex"),
				"Price": token.NewDecimalFromInt(26),
			}),
			token.NewMap(map[string]*token.TaToken{
				"Name":  token.NewString("Gertrude"),
				"Price": token.NewDecimalFromInt(11),
			}),
		),
		}, helpers.Test{Input: `sortByNumber (list 2 4 3 1) ((Item) (. Item)) true`, Binding: nil, Expected: token.NewList(
			token.NewDecimalFromInt(4),
			token.NewDecimalFromInt(3),
			token.NewDecimalFromInt(2),
			token.NewDecimalFromInt(1),
		),
		}, helpers.Test{Input: `sortByNumber (list 2 4 3 1) ((Item) (. Item)) false`, Binding: nil, Expected: token.NewList(
			token.NewDecimalFromInt(1),
			token.NewDecimalFromInt(2),
			token.NewDecimalFromInt(3),
			token.NewDecimalFromInt(4),
		),
		},
	)
}

func TestSortByString(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `sortByString (. List) ((Item) (. Item Name)) false`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Gertrude"),
					"Price": token.NewDecimalFromInt(26),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Alex"),
					"Price": token.NewDecimalFromInt(11),
				}),
			),
		}), Expected: token.NewList(
			token.NewMap(map[string]*token.TaToken{
				"Name":  token.NewString("Alex"),
				"Price": token.NewDecimalFromInt(11),
			}),
			token.NewMap(map[string]*token.TaToken{
				"Name":  token.NewString("Gertrude"),
				"Price": token.NewDecimalFromInt(26),
			}),
		),
		}, helpers.Test{Input: `sortByString (. List) ((Item) (. Item Name)) true`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Alex"),
					"Price": token.NewDecimalFromInt(26),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Gertrude"),
					"Price": token.NewDecimalFromInt(11),
				}),
			),
		}), Expected: token.NewList(
			token.NewMap(map[string]*token.TaToken{
				"Name":  token.NewString("Gertrude"),
				"Price": token.NewDecimalFromInt(11),
			}),
			token.NewMap(map[string]*token.TaToken{
				"Name":  token.NewString("Alex"),
				"Price": token.NewDecimalFromInt(26),
			}),
		),
		}, helpers.Test{Input: `sortByString (list "b" "a" "z" "t") ((Item) (. Item)) false`, Binding: nil, Expected: token.NewList(
			token.NewString("a"),
			token.NewString("b"),
			token.NewString("t"),
			token.NewString("z"),
		),
		}, helpers.Test{Input: `sortByString (list "b" "a" "z" "t") ((Item) (. Item)) true`, Binding: nil, Expected: token.NewList(
			token.NewString("z"),
			token.NewString("t"),
			token.NewString("b"),
			token.NewString("a"),
		),
		},
	)
}

func TestFilter(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `count (filter (. List) ((x) (> (. x Price) 20)))`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Gertrude"),
					"Price": token.NewDecimalFromInt(26),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Alex"),
					"Price": token.NewDecimalFromInt(11),
				}),
			),
		}), Expected: token.NewDecimalFromInt(1),
		}, helpers.Test{Input: `count (filter (. List) ((x) (+ (. x Price) 20)))`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Gertrude"),
					"Price": token.NewDecimalFromInt(26),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Alex"),
					"Price": token.NewDecimalFromInt(11),
				}),
			),
		}), Expected: helpers.Error{},
		}, helpers.Test{Input: `count (filter (. List) ((x) (panic)))`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewList(
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Gertrude"),
					"Price": token.NewDecimalFromInt(26),
				}),
				token.NewMap(map[string]*token.TaToken{
					"Name":  token.NewString("Alex"),
					"Price": token.NewDecimalFromInt(11),
				}),
			),
		}), Expected: helpers.Error{},
		}, helpers.Test{Input: `filter (list 1 4 7 12 24 48) ((x) (> (. x) 10))`, Binding: nil, Expected: token.NewList(
			token.NewDecimalFromInt(12),
			token.NewDecimalFromInt(24),
			token.NewDecimalFromInt(48),
		),
		}, helpers.Test{Input: `filter (list "Sasquatch" "Front squats" "Caramel" "Cart items") ((x) (contains (. x) "squat"))`, Binding: nil, Expected: token.NewList(
			token.NewString("Sasquatch"),
			token.NewString("Front squats"),
		),
		},
	)
}
