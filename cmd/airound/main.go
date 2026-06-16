// Command airound is the program entry point.
// It wires a tiny demo of the feature-flag service from internal/flagservice.
package main

import (
	"fmt"

	"airound/internal/flagservice"
	"airound/internal/flagstore"
)

func main() {
	svc := flagservice.NewFlagService()

	if err := svc.Set(flagstore.Flag{
		ID:           "new-checkout",
		Name:         "New checkout flow",
		Type:         flagstore.Boolean,
		DefaultValue: false,
		Enabled:      true,
	}); err != nil {
		fmt.Println("set failed:", err)
		return
	}

	val, err := svc.Evaluate("new-checkout", "user-123")
	if err != nil {
		fmt.Println("evaluate failed:", err)
		return
	}
	fmt.Printf("flag %q evaluates to %v for user-123\n", "new-checkout", val)

	// Missing flag → wrapped ErrNotFound.
	if _, err := svc.Evaluate("does-not-exist", "user-123"); err != nil {
		fmt.Println("expected miss:", err)
	}
}
