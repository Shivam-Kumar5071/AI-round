// Package flagstore is a concurrency-safe in-memory store of feature flags.
// It handles storage and retrieval only — no flag evaluation/targeting logic.
package flagstore

import (
	"errors"
	"sync"
)

// FlagType is a string enum of the kinds of value a flag carries.
type FlagType string

const (
	Boolean FlagType = "boolean"
	String  FlagType = "string"
	Integer FlagType = "integer"
)

// valid reports whether t is one of the known FlagType constants.
func (t FlagType) valid() bool {
	switch t {
	case Boolean, String, Integer:
		return true
	default:
		return false
	}
}

// Flag is a single feature-flag definition (pure data; no behavior).
type Flag struct {
	ID           string
	Name         string
	Type         FlagType
	DefaultValue any
	Enabled      bool
}

// Sentinel errors, compared by callers with errors.Is.
var (
	ErrEmptyID      = errors.New("flag id must not be empty")
	ErrInvalidType  = errors.New("flag type is not a known FlagType")
	ErrTypeMismatch = errors.New("default value does not match flag type")
	ErrNotFound     = errors.New("flag not found")
)

// FlagStore is a concurrency-safe in-memory store of flags keyed by ID.
type FlagStore struct {
	mu    sync.RWMutex    // guards flags
	flags map[string]Flag // keyed by Flag.ID
}

// NewFlagStore returns a ready-to-use store. A constructor is required because a
// nil map panics on write, so the zero value is intentionally not usable.
func NewFlagStore() *FlagStore {
	return &FlagStore{flags: make(map[string]Flag)}
}

// Set validates and stores flag, overwriting any existing flag with the same ID
// (upsert). On any validation error nothing is stored. Errors: ErrEmptyID,
// ErrInvalidType, ErrTypeMismatch.
func (s *FlagStore) Set(flag Flag) error {
	if flag.ID == "" {
		return ErrEmptyID
	}
	if !flag.Type.valid() {
		return ErrInvalidType
	}
	if !valueMatchesType(flag.Type, flag.DefaultValue) {
		return ErrTypeMismatch
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.flags[flag.ID] = flag
	return nil
}

// Get returns the flag stored under id. If no such flag exists it returns the
// zero Flag and ErrNotFound.
func (s *FlagStore) Get(id string) (Flag, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	flag, ok := s.flags[id]
	if !ok {
		return Flag{}, ErrNotFound
	}
	return flag, nil
}

// valueMatchesType reports whether v's concrete type matches the declared FlagType.
// A nil value never matches — every stored flag must carry a concrete default.
func valueMatchesType(t FlagType, v any) bool {
	switch t {
	case Boolean:
		_, ok := v.(bool)
		return ok
	case String:
		_, ok := v.(string)
		return ok
	case Integer:
		_, ok := v.(int)
		return ok
	default:
		return false
	}
}
