// Package b is a made-up dependency that needs example.com/lib v1.5.0
// for correct rounding, and says so in its go.mod.
package b

import "example.com/lib"

// Total returns the total of the amounts in cents.
func Total(amounts ...float64) int {
	t := 0
	for _, a := range amounts {
		t += lib.Cents(a)
	}
	return t
}
