package flagservice

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"airound/internal/flagstore"
)

// TestSetGet covers delegation of Set/Get to the underlying store.
func TestSetGet(t *testing.T) {
	t.Run("Set_Valid_DelegatesToStore", func(t *testing.T) {
		svc := NewFlagService()
		f := flagstore.Flag{ID: "a", Name: "A", Type: flagstore.Boolean, DefaultValue: true, Enabled: true}

		err := svc.Set(f)

		require.NoError(t, err)
		got, err := svc.Get("a")
		require.NoError(t, err)
		assert.Equal(t, f, got)
	})

	t.Run("Set_Invalid_PropagatesError", func(t *testing.T) {
		svc := NewFlagService()

		err := svc.Set(flagstore.Flag{ID: "", Type: flagstore.Boolean, DefaultValue: true})

		assert.ErrorIs(t, err, flagstore.ErrEmptyID)
	})

	t.Run("Get_Existing_ReturnsFlag", func(t *testing.T) {
		svc := NewFlagService()
		f := flagstore.Flag{ID: "x", Name: "X", Type: flagstore.String, DefaultValue: "v"}
		require.NoError(t, svc.Set(f))

		got, err := svc.Get("x")

		require.NoError(t, err)
		assert.Equal(t, f, got)
	})

	t.Run("Get_Missing_ReturnsNotFound", func(t *testing.T) {
		svc := NewFlagService()

		got, err := svc.Get("missing")

		assert.ErrorIs(t, err, flagstore.ErrNotFound)
		assert.Equal(t, flagstore.Flag{}, got)
	})
}

// TestEvaluate covers default-value resolution for each type, the not-found path,
// and that userId is ignored this round.
func TestEvaluate(t *testing.T) {
	t.Run("Evaluate_Boolean_ReturnsDefault", func(t *testing.T) {
		svc := NewFlagService()
		require.NoError(t, svc.Set(flagstore.Flag{ID: "b", Type: flagstore.Boolean, DefaultValue: true}))

		val, err := svc.Evaluate("b", "u1")

		require.NoError(t, err)
		assert.Equal(t, true, val)
	})

	t.Run("Evaluate_String_ReturnsDefault", func(t *testing.T) {
		svc := NewFlagService()
		require.NoError(t, svc.Set(flagstore.Flag{ID: "s", Type: flagstore.String, DefaultValue: "v"}))

		val, err := svc.Evaluate("s", "u1")

		require.NoError(t, err)
		assert.Equal(t, "v", val)
	})

	t.Run("Evaluate_Integer_ReturnsDefault", func(t *testing.T) {
		svc := NewFlagService()
		require.NoError(t, svc.Set(flagstore.Flag{ID: "i", Type: flagstore.Integer, DefaultValue: 7}))

		val, err := svc.Evaluate("i", "u1")

		require.NoError(t, err)
		assert.Equal(t, 7, val)
	})

	t.Run("Evaluate_Missing_ReturnsNotFound", func(t *testing.T) {
		svc := NewFlagService()

		val, err := svc.Evaluate("missing", "u")

		assert.ErrorIs(t, err, flagstore.ErrNotFound)
		assert.Nil(t, val)
	})

	t.Run("Evaluate_EmptyUserID_StillReturnsDefault", func(t *testing.T) {
		svc := NewFlagService()
		require.NoError(t, svc.Set(flagstore.Flag{ID: "i", Type: flagstore.Integer, DefaultValue: 42}))

		val, err := svc.Evaluate("i", "")

		require.NoError(t, err)
		assert.Equal(t, 42, val)
	})
}
