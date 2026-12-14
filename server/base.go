package server

import (
	"bufio"
	"fmt"
	"net"
	"sync"
)

type Player struct {
	name string
	id int
}

type clientCount struct {
	m         sync.Mutex
	clientNum int
}

func handleCommand(p Player, cmd string) (string, error) {
	execCommand(p, cmd)
	return "", nil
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
		response, err := handleCommand(p, msg)
		if err != nil {
			fmt.Fprint(con, "Error handling command:", err)
		}
		fmt.Fprint(con, response)
	}
	// counter.clientNum -= 1
}

func StartServer(port int, clientCap int) (net.Conn, error) {
	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	counter := clientCount{sync.Mutex{}, 0}
	if err != nil {
		return nil, err
	}

	defer listener.Close()

	for {
		var clientCon net.Conn
		if counter.clientNum < clientCap {
			clientCon, err = listener.Accept()
			if err != nil {
				return nil, err
			}
			go handleConnection(clientCon, &counter)
			counter.clientNum += 1
		}
	}
}
