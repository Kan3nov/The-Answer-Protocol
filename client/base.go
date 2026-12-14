package client

import (
	"bufio"
	"fmt"
	"net"
	"sync"
)

type ConMutex struct {
	Con    net.Conn
	Cmutex sync.Mutex
	Reader *bufio.Reader
}

func InitiateClient(port int) (*ConMutex, error) {
	con, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		return nil, err
	}
	conM := &ConMutex{
        Con:    con,
        Reader: bufio.NewReader(con),
    }
	return conM, nil
}

func SendMsg(conM *ConMutex, msg string) error {
	conM.Cmutex.Lock()
	defer conM.Cmutex.Unlock()
	_, err := fmt.Fprintln(conM.Con, msg)
    return err
}

func ReceiveMsg(conM *ConMutex) (response string, err error) {
	 return conM.Reader.ReadString('\n')
}
