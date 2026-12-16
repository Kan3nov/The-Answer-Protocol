package main

import (
	"fmt"

	"github.com/qa3boos/tap/server"
	yamlparser "github.com/qa3boos/tap/server/yamlParser"
)

func main() {
	config, err := yamlparser.LoadConfig("server/config/config.yaml")
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println(config.Items)
	port := 8000
	server.StartServer(port, 2)
}
