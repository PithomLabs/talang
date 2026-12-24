package safe

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVersionsArePinned(t *testing.T) {
	assert.Equal(t, "1", EvaluatorVersion)
	assert.Equal(t, "1", FunctionSetVersion)
}

func TestDefaultConfigValidates(t *testing.T) {
	require.NoError(t, DefaultConfig().Validate())
}

func TestZeroConfigFailsValidation(t *testing.T) {
	require.Error(t, Config{}.Validate())
}

func TestNegativeBoundFailsValidation(t *testing.T) {
	cfg := DefaultConfig()
	cfg.MaxSteps = -1
	require.Error(t, cfg.Validate())
}
