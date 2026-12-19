package main

import (
	// "fmt"

	"fmt"
	"os"

	"github.com/qa3boos/tap/server"
	worldcreater "github.com/qa3boos/tap/server/worldCreater"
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
