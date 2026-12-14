package main

import (
	"fmt"

	"github.com/qa3boos/tap/cli"
	"github.com/qa3boos/tap/server"
)

func main() {
	port := 8000
	go server.StartServer(port, 2)
	err := cli.InitiateCLI(port)
	if err != nil {
		fmt.Println(err)
	}
}
