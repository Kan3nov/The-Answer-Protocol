// Keep the TCP code here so the interface can call it
package client

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"

	"github.com/qa3boos/tap/server"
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

func SendMsg(conM *ConMutex, Type string, Body string) error {
	conM.Cmutex.Lock()
	defer conM.Cmutex.Unlock()
	msg := server.Msg{Type: Type, Body: Body}
	msgJson, _ := json.Marshal(msg)
	_, err := fmt.Fprintln(conM.Con, string(msgJson))
	return err
}

func ReceiveMsg(conM *ConMutex) (response server.Msg, err error) {
	s, err := conM.Reader.ReadString('\n')
	if err != nil {
		return
	}
	s = strings.TrimSpace(s)
	err = json.Unmarshal([]byte(s), &response)
	return
}
