package server

import (
	"bufio"
	"fmt"
	"net"
	"sync"
)

type Player struct {
	name string
	id   int
}

type clientCount struct {
	m         sync.Mutex
	clientNum int
}

func handleCommand(p Player, cmd string) (response string, err error) {
	execCommand(p, cmd)
	response = fmt.Sprintf("Echo (%s)\n", cmd[:len(cmd)-1])
	return response, nil
}

func execCommand(p Player, cmd string) error {
	return nil
}

func handleConnection(con net.Conn, counter *clientCount) {
	var p Player
	defer con.Close()

	reader := bufio.NewReader(con)
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprint(con, "Error handling command:", err)
		}
		fmt.Println("\nServer: Received from client:", msg)
		response, err := handleCommand(p, msg)
		if err != nil {
			fmt.Fprint(con, "Error handling command:", err)
		}
		fmt.Fprint(con, response)
	}
	// counter.clientNum -= 1
}

func StartServer(port int, clientCap int) (err error) {
	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	counter := clientCount{sync.Mutex{}, 0}
	if err != nil {
		fmt.Println(err)
	}

	defer listener.Close()
	fmt.Println("Server is up and running...")
	for {
		var clientCon net.Conn
		if counter.clientNum < clientCap {
			clientCon, err = listener.Accept()
			if err != nil {
				fmt.Println(err)
			}
			fmt.Println("\nServer: Client Connected")
			go handleConnection(clientCon, &counter)
			counter.clientNum += 1
		}
	}
}
