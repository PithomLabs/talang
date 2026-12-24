package token_test

import (
	"testing"
	"time"

	"github.com/PithomLabs/talang/lexer"
	"github.com/PithomLabs/talang/token"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCanonicalJSONDeterministic(t *testing.T) {
	first, err := token.CanonicalJSON(lexer.MustLex("(and (= (. vendor tier) \"gold\") (> (. vendor score) 10))"))
	require.NoError(t, err)
	second, err := token.CanonicalJSON(lexer.MustLex("(and (= (. vendor tier) \"gold\") (> (. vendor score) 10))"))
	require.NoError(t, err)
	assert.Equal(t, string(first), string(second))
}

func TestCanonicalJSONMapKeyOrderIndependent(t *testing.T) {
	a := token.NewMap(map[string]*token.TaToken{"x": token.NewString("1"), "y": token.NewString("2")})
	b := token.NewMap(map[string]*token.TaToken{"y": token.NewString("2"), "x": token.NewString("1")})
	ca, err := token.CanonicalJSON(a)
	require.NoError(t, err)
	cb, err := token.CanonicalJSON(b)
	require.NoError(t, err)
	assert.Equal(t, string(ca), string(cb))
}

func TestCanonicalJSONTimeNormalizedToUTC(t *testing.T) {
	est := time.FixedZone("EST", -5*3600)
	a := &token.TaToken{Kind: token.Time, Time: time.Date(2026, 1, 2, 15, 4, 5, 0, time.UTC)}
	b := &token.TaToken{Kind: token.Time, Time: time.Date(2026, 1, 2, 10, 4, 5, 0, est)}
	ca, err := token.CanonicalJSON(a)
	require.NoError(t, err)
	cb, err := token.CanonicalJSON(b)
	require.NoError(t, err)
	assert.Equal(t, string(ca), string(cb))
	assert.Contains(t, string(ca), "2026-01-02T15:04:05Z")
}

func TestCanonicalJSONMissingCarriesReason(t *testing.T) {
	c, err := token.CanonicalJSON(token.NewMissing("no such attribute: x"))
	require.NoError(t, err)
	assert.Contains(t, string(c), "no such attribute: x")
}

func TestDigestChangesWithText(t *testing.T) {
	a, err := token.Digest(lexer.MustLex("(= 1 1)"))
	require.NoError(t, err)
	b, err := token.Digest(lexer.MustLex("(= 1 2)"))
	require.NoError(t, err)
	assert.Len(t, a, 64)
	assert.NotEqual(t, a, b)
}

func TestDigestGoldenVector(t *testing.T) {
	// Pinned vector: the encoder must stay byte-stable unless the
	// evaluator version is deliberately bumped.
	d, err := token.Digest(lexer.MustLex("(= 1 1)"))
	require.NoError(t, err)
	assert.Equal(t, "eb591441d2578543a439c16d98af738e1614e7a96d5aa51cae9d9cf204ce9f32", d)
}

func TestCanonicalJSONRejectsPathologicalDepth(t *testing.T) {
	deep := token.NewString("leaf")
	for i := 0; i < 20000; i++ {
		deep = token.NewList(deep)
	}
	_, err := token.CanonicalJSON(deep)
	require.Error(t, err)
}
