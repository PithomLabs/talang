package cmp_test

import (
	"testing"

	"github.com/PithomLabs/talang/lexer"

	helpers "github.com/PithomLabs/talang/testhelpers"
	"github.com/PithomLabs/talang/token"
)

func TestEqual(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(= 1)`, Binding: nil, Expected: lexer.MustLex(`= 1`)},
		helpers.Test{Input: `(= 1 1)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(= "Hello World" "Hello World")`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(= true true)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(= 2006-01-02T15:04:05Z 2006-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(= 1 "1")`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(= "Hello" "Bye")`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(= "Hello" "Hello" "Bye")`, Binding: nil, Expected: token.NewBool(false)},
	)
}

func TestNotEqual(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(!= 1)`, Binding: nil, Expected: lexer.MustLex(`!= 1`)},
		helpers.Test{Input: `(!= 1 1)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(!= "Hello World" "Hello World")`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(!= true true)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(!= 2006-01-02T15:04:05Z 2006-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(!= 1 "1")`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(!= "Hello" "Bye")`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(!= "Hello" "Hello" "Bye")`, Binding: nil, Expected: token.NewBool(false)},
	)
}

func TestGreaterThanDecimal(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(> 0)`, Binding: nil, Expected: lexer.MustLex(`> 0`)},
		helpers.Test{Input: `(> 0 1)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(> 1 1)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(> 2 1)`, Binding: nil, Expected: token.NewBool(true)},
	)
}

func TestGreaterThanTime(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(> 2006-01-02T15:04:05Z)`, Binding: nil, Expected: lexer.MustLex(`> 2006-01-02T15:04:05Z`)},
		helpers.Test{Input: `(> 2006-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(> 2007-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(> 2008-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(true)},
	)
}

func TestLessThanDecimal(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(< 0)`, Binding: nil, Expected: lexer.MustLex(`< 0`)},
		helpers.Test{Input: `(< 0 1)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(< 1 1)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(< 2 1)`, Binding: nil, Expected: token.NewBool(false)},
	)
}

func TestLessThanTime(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(< 2006-01-02T15:04:05Z)`, Binding: nil, Expected: lexer.MustLex(`< 2006-01-02T15:04:05Z`)},
		helpers.Test{Input: `(< 2006-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(< 2007-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(< 2008-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(false)},
	)
}

func TestGreaterThanOrEqualDecimal(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(>= 0)`, Binding: nil, Expected: lexer.MustLex(`>= 0`)},
		helpers.Test{Input: `(>= 0 1)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(>= 1 1)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(>= 2 1)`, Binding: nil, Expected: token.NewBool(true)},
	)
}

func TestGreaterThanOrEqualTime(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(>= 2006-01-02T15:04:05Z)`, Binding: nil, Expected: lexer.MustLex(`>= 2006-01-02T15:04:05Z`)},
		helpers.Test{Input: `(>= 2006-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(>= 2007-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(>= 2008-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(true)},
	)
}

func TestLessThanOrEqualDecimal(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(<= 0)`, Binding: nil, Expected: lexer.MustLex(`<= 0`)},
		helpers.Test{Input: `(<= 0 1)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(<= 1 1)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(<= 2 1)`, Binding: nil, Expected: token.NewBool(false)},
	)
}

func TestLessThanOrEqualTime(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(<= 2006-01-02T15:04:05Z)`, Binding: nil, Expected: lexer.MustLex(`<= 2006-01-02T15:04:05Z`)},
		helpers.Test{Input: `(<= 2006-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(<= 2007-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(<= 2008-01-02T15:04:05Z 2007-01-02T15:04:05Z)`, Binding: nil, Expected: token.NewBool(false)},
	)
}

func TestBetweenDecimal(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(between 1 0 3)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(between 1 2 0 3)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(between 0 0 2)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(between 2 0 2)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(between 1 4 0 3)`, Binding: nil, Expected: token.NewBool(false)},
	)
}

func TestBetweenTime(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `(between 2007-01-02T00:00:00Z 2006-01-02T00:00:00Z 2009-01-02T00:00:00Z)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(between 2007-01-02T00:00:00Z 2008-01-02T00:00:00Z 2006-01-02T00:00:00Z 2009-01-02T00:00:00Z)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(between 2006-01-02T00:00:00Z 2006-01-02T00:00:00Z 2008-01-02T00:00:00Z)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(between 2008-01-02T00:00:00Z 2006-01-02T00:00:00Z 2008-01-02T00:00:00Z)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `(between 2007-01-02T00:00:00Z 2010-01-02T00:00:00Z 2006-01-02T00:00:00Z 2009-01-02T00:00:00Z)`, Binding: nil, Expected: token.NewBool(false)},
	)
}

func TestOr(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `or false false false false false`, Binding: nil, Expected: token.NewBool(false)}, helpers.Test{Input: `or false false false true false`, Binding: nil, Expected: token.NewBool(true)}, helpers.Test{Input: `or (. List True) false`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewMap(map[string]*token.TaToken{
				"True":  token.NewBool(true),
				"False": token.NewBool(false),
			}),
		}), Expected: token.NewBool(true),
		}, helpers.Test{Input: `or false`, Binding: nil, Expected: token.NewBool(false)}, helpers.Test{Input: `or true`, Binding: nil, Expected: token.NewBool(true)}, helpers.Test{Input: `or (> 1 1)`, Binding: nil, Expected: token.NewBool(false)}, helpers.Test{Input: `or (> 2 2) false true`, Binding: nil, Expected: token.NewBool(true)}, helpers.Test{Input: `or (+ 2 2)`, Binding: nil, Expected: helpers.Error{}},
		// Collections evaluate to true
		helpers.Test{Input: `or (list 1 2 3)`, Binding: nil, Expected: token.NewBool(true)}, helpers.Test{Input: `or (map (list "World" "Universe") ((x) (+ "Hello " (. x))))`, Binding: nil, Expected: token.NewBool(true)},
	)
}

func TestAnd(t *testing.T) {
	helpers.RunTests(t,
		helpers.Test{Input: `and false false false false false`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `and true true true`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `and (. List True) true`, Binding: token.NewMap(map[string]*token.TaToken{
			"List": token.NewMap(map[string]*token.TaToken{
				"True":  token.NewBool(true),
				"False": token.NewBool(false),
			}),
		}), Expected: token.NewBool(true),
		},
		helpers.Test{Input: `and false false`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `and true`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `and (> 1 1)`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `and (> 2 1) true`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `and (+ 2 2)`, Binding: nil, Expected: helpers.Error{}},
		helpers.Test{Input: `and (list 1 2 3) false`, Binding: nil, Expected: token.NewBool(false)},
		helpers.Test{Input: `and (list 1 2 3)`, Binding: nil, Expected: token.NewBool(true)},
		helpers.Test{Input: `(and)`, Binding: nil, Expected: token.NewBool(true)},
	)
}
