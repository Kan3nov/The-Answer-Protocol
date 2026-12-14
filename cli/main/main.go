package main

import (
	"fmt"

	"github.com/qa3boos/tap/cli"
)

func main() {
	port := 8000
	err := cli.InitiateCLI(port)
	if err != nil {
		fmt.Println(err)
	}
}
