package main

import (
	"github.com/qa3boos/tap/server"
)

func main() {
	port := 8000
	server.StartServer(port, 2)
}
