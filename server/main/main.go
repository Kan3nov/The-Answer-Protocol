// Build a separate program for the server
package main

// Load the packages used by this file
import (
	// Format text and write it to a terminal or connection
	"fmt"
	// Start the listener using the server package
	"github.com/qa3boos/tap/server"
	// Use the world types and the YAML loader
	worldcreater "github.com/qa3boos/tap/server/worldcreater"
	// Use the operating system's exit status to report a startup error.
	"os"
)

// Load the game world before accepting any clients
func main() {
	// Keep the error returned by loading or starting the server
	var err error
	// Read the YAML path relative to the project root
	config, err := worldcreater.LoadConfig("server/config/config.yaml")
	// Check whether the file or world data failed to load
	if err != nil {
		// Print the reason in the server terminal
		fmt.Println(err)
		// End the process with a failure code
		os.Exit(1)
	}
	// Listen on port 8000
	port := 8000
	// Let the server handle up to two connections at a time
	err = server.StartServer(port, 2, config)
	// Print the result if the server loop returns
	fmt.Println("Error running server.\n", err)
}
