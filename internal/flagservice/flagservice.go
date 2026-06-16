// Package flagservice is the application-facing API over a flagstore.FlagStore.
// Set/Get delegate straight to the store; Evaluate resolves a flag's default value.
package flagservice

import (
	"fmt"

	"airound/internal/flagstore"
)

// FlagService is the application-facing API over a FlagStore.
type FlagService struct {
	store *flagstore.FlagStore // pointer: the store holds a mutex and must not be copied
}

// NewFlagService returns a service backed by a fresh, empty store.
func NewFlagService() *FlagService {
	return &FlagService{store: flagstore.NewFlagStore()}
}

// Set validates and stores flag by delegating to the underlying store.
func (s *FlagService) Set(flag flagstore.Flag) error {
	return s.store.Set(flag)
}

// Get returns the flag stored under id, delegating to the underlying store.
func (s *FlagService) Get(id string) (flagstore.Flag, error) {
	return s.store.Get(id)
}

// Evaluate resolves flagName (the flag ID) and returns its default value. It
// returns a wrapped flagstore.ErrNotFound if the flag does not exist.
// userId is reserved for future targeting logic and is ignored this round.
func (s *FlagService) Evaluate(flagName, userId string) (any, error) {
	flag, err := s.store.Get(flagName)
	if err != nil {
		return nil, fmt.Errorf("evaluate %q: %w", flagName, err)
	}
	return flag.DefaultValue, nil
}
