package client

import (
	"bufio"
	"fmt"
	"net"
)

func InitiateClient(port int) (con net.Conn, err error) {
	con, err = net.Dial("tcp", fmt.Sprintf("localhost:%d", port))
	return
}

func SendMsg(server net.Conn, msg string) (response string, err error) {
	_, err = server.Write([]byte(msg))
	if err != nil {
		return
	}
	reader := bufio.NewReader(server)
	for {
		buff, err := reader.ReadString('\n')
		response += buff
		if err == nil {
			break
		}
	}
	return
}
