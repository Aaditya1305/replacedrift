// Package lib is a made-up dependency. v1.2.0 rounds prices down.
package lib

const Version = "v1.2.0"

// Cents converts an amount to cents. This version truncates, so 0.29
// becomes 28.
func Cents(amount float64) int { return int(amount * 100) }
