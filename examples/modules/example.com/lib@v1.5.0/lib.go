// Package lib is a made-up dependency. v1.5.0 fixes rounding.
package lib

import "math"

const Version = "v1.5.0"

// Cents converts an amount to cents, rounded to the nearest cent.
func Cents(amount float64) int { return int(math.Round(amount * 100)) }
