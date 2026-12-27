// Start the terminal client from this package
package main

import (
	"github.com/qa3boos/tap/tui"
)

func main() {
	port := 8000
	tui.InitiateCLI(port)
}
