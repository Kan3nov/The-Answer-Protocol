// Start the terminal client from this package
package main

// Load the packages used by this file
import (
	// Load the terminal interface from this project
	"github.com/qa3boos/tap/tui"
)

// Run this function when you launch the terminal client
func main() {
	// Use the same port as the game server
	port := 8000
	// Open the connection and keep the UI running until the user exits
	tui.InitiateCLI(port)
}
