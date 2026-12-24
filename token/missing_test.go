package token

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The Missing kind marks a value that could not be resolved: an absent
// binding, or a null/unavailable input propagated through an operation.
// Missing is distinct from Null (an explicitly supplied null value).

func TestMissingKindString(t *testing.T) {
	assert.Equal(t, "Missing", Missing.String())
}

func TestKindFromStringMissing(t *testing.T) {
	assert.Equal(t, Missing, KindFromString("missing"))
}

func TestMissingIsNotAtom(t *testing.T) {
	// Strict signatures over Atom must reject Missing by default.
	assert.True(t, Missing&Atom != Missing)
	assert.True(t, Missing&Any != Missing)
}

func TestNewMissing(t *testing.T) {
	m := NewMissing("no such attribute: vendor.risk_score")
	require.NotNil(t, m)
	assert.True(t, m.IsMissing())
	assert.False(t, m.IsNull())
	assert.Equal(t, "no such attribute: vendor.risk_score", m.MissingReason)
}

func TestMissingCopyPreservesReason(t *testing.T) {
	src := NewMissing("stale fact")
	dst := NewNull()
	Copy(dst, src)
	require.True(t, dst.IsMissing())
	assert.Equal(t, "stale fact", dst.MissingReason)
}

func TestMissingEqual(t *testing.T) {
	assert.True(t, NewMissing("a").Equal(NewMissing("a")))
	assert.False(t, NewMissing("a").Equal(NewMissing("b")))
	assert.False(t, NewMissing("a").Equal(NewNull()))
	assert.False(t, NewNull().Equal(NewMissing("a")))
}

func TestMissingStringify(t *testing.T) {
	assert.Contains(t, NewMissing("gone").Stringify(), "gone")
}
