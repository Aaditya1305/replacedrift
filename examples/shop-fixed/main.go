// Command shop prints the total of two prices using example.com/b, and the
// version of example.com/lib the build used.
package main

import (
	"fmt"

	"example.com/b"
	"example.com/lib"
)

func main() {
	fmt.Printf("lib %s, total of 0.29 and 0.57: %d cents\n", lib.Version, b.Total(0.29, 0.57))
}
