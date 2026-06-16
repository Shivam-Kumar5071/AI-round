package flagstore

import (
	"fmt"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestSet covers the happy paths, overwrite semantics, and every validation error.
func TestSet(t *testing.T) {
	t.Run("Set_ValidBoolean_Stored", func(t *testing.T) {
		s := NewFlagStore()
		f := Flag{ID: "b", Name: "Bool flag", Type: Boolean, DefaultValue: true, Enabled: true}

		err := s.Set(f)

		require.NoError(t, err)
		got, err := s.Get("b")
		require.NoError(t, err)
		assert.Equal(t, f, got)
	})

	t.Run("Set_ValidString_Stored", func(t *testing.T) {
		s := NewFlagStore()
		f := Flag{ID: "s", Name: "Str flag", Type: String, DefaultValue: "hello", Enabled: false}

		err := s.Set(f)

		require.NoError(t, err)
		got, err := s.Get("s")
		require.NoError(t, err)
		assert.Equal(t, f, got)
	})

	t.Run("Set_ValidInteger_Stored", func(t *testing.T) {
		s := NewFlagStore()
		f := Flag{ID: "i", Name: "Int flag", Type: Integer, DefaultValue: 42, Enabled: true}

		err := s.Set(f)

		require.NoError(t, err)
		got, err := s.Get("i")
		require.NoError(t, err)
		assert.Equal(t, f, got)
	})

	t.Run("Set_ExistingID_Overwrites", func(t *testing.T) {
		s := NewFlagStore()
		require.NoError(t, s.Set(Flag{ID: "x", Type: Integer, DefaultValue: 1}))

		err := s.Set(Flag{ID: "x", Type: Integer, DefaultValue: 2, Enabled: true})

		require.NoError(t, err)
		got, err := s.Get("x")
		require.NoError(t, err)
		assert.Equal(t, 2, got.DefaultValue)
		assert.True(t, got.Enabled)
	})

	t.Run("Set_EmptyID_ReturnsError", func(t *testing.T) {
		s := NewFlagStore()

		err := s.Set(Flag{ID: "", Type: Boolean, DefaultValue: true})

		assert.ErrorIs(t, err, ErrEmptyID)
		_, getErr := s.Get("")
		assert.ErrorIs(t, getErr, ErrNotFound) // nothing partial stored
	})

	t.Run("Set_UnknownType_ReturnsError", func(t *testing.T) {
		s := NewFlagStore()

		err := s.Set(Flag{ID: "u", Type: FlagType("float"), DefaultValue: 1.0})

		assert.ErrorIs(t, err, ErrInvalidType)
		_, getErr := s.Get("u")
		assert.ErrorIs(t, getErr, ErrNotFound)
	})

	t.Run("Set_BooleanWithStringValue_ReturnsError", func(t *testing.T) {
		s := NewFlagStore()

		err := s.Set(Flag{ID: "m", Type: Boolean, DefaultValue: "not-a-bool"})

		assert.ErrorIs(t, err, ErrTypeMismatch)
		_, getErr := s.Get("m")
		assert.ErrorIs(t, getErr, ErrNotFound)
	})

	t.Run("Set_NilValue_ReturnsError", func(t *testing.T) {
		s := NewFlagStore()

		err := s.Set(Flag{ID: "n", Type: Integer, DefaultValue: nil})

		assert.ErrorIs(t, err, ErrTypeMismatch)
		_, getErr := s.Get("n")
		assert.ErrorIs(t, getErr, ErrNotFound)
	})
}

// TestGet covers retrieval of an existing flag and the not-found path.
func TestGet(t *testing.T) {
	t.Run("Get_Existing_ReturnsFlag", func(t *testing.T) {
		s := NewFlagStore()
		f := Flag{ID: "a", Name: "A", Type: String, DefaultValue: "v"}
		require.NoError(t, s.Set(f))

		got, err := s.Get("a")

		require.NoError(t, err)
		assert.Equal(t, f, got)
	})

	t.Run("Get_Missing_ReturnsNotFound", func(t *testing.T) {
		s := NewFlagStore()

		got, err := s.Get("missing")

		assert.ErrorIs(t, err, ErrNotFound)
		assert.Equal(t, Flag{}, got) // zero value on miss
	})
}

// TestConcurrent_SetGet_NoRace hammers the store from many goroutines on both
// distinct and shared IDs. Run under -race, it proves the locking is correct.
func TestConcurrent_SetGet_NoRace(t *testing.T) {
	s := NewFlagStore()
	const goroutines = 50

	var wg sync.WaitGroup
	wg.Add(goroutines)
	for g := 0; g < goroutines; g++ {
		go func(g int) {
			defer wg.Done()
			id := fmt.Sprintf("flag-%d", g%10) // 10 shared keys → real contention
			for i := 0; i < 100; i++ {
				_ = s.Set(Flag{ID: id, Type: Integer, DefaultValue: i})
				_, _ = s.Get(id)
			}
		}(g)
	}
	wg.Wait()

	// Every shared key must have survived with a valid stored value.
	for k := 0; k < 10; k++ {
		got, err := s.Get(fmt.Sprintf("flag-%d", k))
		require.NoError(t, err)
		assert.Equal(t, Integer, got.Type)
	}
}
