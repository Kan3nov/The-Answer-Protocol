// Build a separate program for the server
package main

import (
	"fmt"
	"os"

	"github.com/qa3boos/tap/server"
	worldcreater "github.com/qa3boos/tap/server/worldcreater"
)

func main() {
	var err error
	config, err := worldcreater.LoadConfig("server/config/config.yaml")
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
	port := 8000
	err = server.StartServer(port, 2, config)
	fmt.Println("Error running server.\n", err)
}
