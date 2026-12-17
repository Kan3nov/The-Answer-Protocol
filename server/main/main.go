package main

import (
	// "fmt"

	"fmt"

	"github.com/qa3boos/tap/server"
	// yamlparser "github.com/qa3boos/tap/server/yamlParser"
)

func main() {
	var err error
	// config, err := yamlparser.LoadConfig("server/config/config.yaml")
	// if err != nil {
	// 	fmt.Println(err)
	// }
	port := 8000
	err = server.StartServer(port, 2)
	fmt.Println("Error starting server.\n", err)
}
