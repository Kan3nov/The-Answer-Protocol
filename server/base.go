package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

type Player struct {
	name string
}

type Msg struct {
	Type string //`json:"type"`
	Body string //`json:"body"`
}

type clientCount struct {
	m         sync.Mutex
	clientNum int
}

var names []string
var commands = []string{"CONNECT", "LOOK", "MOVE", "CHAT", "TAKE", "DROP", "INVENTORY", "TALK",
	"ATTACK", "STATUS", "QUEST", "QUESTS", "WHO", "GROUP", "QUIT"}

func is_cmd(s string) bool {
	for _, cmd := range commands {
		if strings.ToUpper(s) == cmd {
			return true
		}
	}
	return false
}

func handleMsg(p *Player, s string) (response string, err error) {
	s = strings.TrimSpace(s)
	var msg Msg
	err = json.Unmarshal([]byte(s), &msg)
	if err != nil {
		return
	}
	words := strings.Fields(msg.Body)
	if !is_cmd(words[0]) {
		response = "ERR 101 INVALID_CMD"
		return
	}
	response = execCommand(p, words)
	return
}

func execCommand(p *Player, words []string) (response string) {
	words[0] = strings.ToUpper(words[0])
	switch words[0] {
	case "CONNECT":
		response = connect(p, words)
	case "QUIT":
		response = quit(p, words)
	}
	return
}

func handleConnection(con net.Conn, counter *clientCount) {
	var p Player
	defer func() {
		counter.m.Lock()
		counter.clientNum--
		counter.m.Unlock()
		con.Close()
	}()

	reader := bufio.NewReader(con)
	con.SetReadDeadline(time.Now().Add(15 * time.Second))
	fmt.Fprint(con, "OK hello proto=1\n")
	fmt.Printf("Client %s connected \n", con.RemoteAddr().String())
	for {
		var buff string
		var err error
		for {
			buff, err = reader.ReadString('\n')
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					fmt.Println("Client heartbeat timeout:", con.RemoteAddr())
				} else if ok {
					fmt.Println("Client disconnected:", con.RemoteAddr(), err)
				} else {
					fmt.Printf("Unexpected error handling client %s message.\n%s\n", con.RemoteAddr(), err)
				}
				return
			}
			if strings.TrimSpace(buff) == `{"type":"PING"}` {
				con.SetReadDeadline(time.Now().Add(15 * time.Second))
				continue
			}
			break
		}
		response, err := handleMsg(&p, buff)
		if err != nil {
			fmt.Fprint(con, "Error handling command:", err)
		}
		fmt.Fprint(con, response+"\n")
		if response == "OK bye" {
			fmt.Printf("Client %s disconnected \n", con.RemoteAddr().String())
			break
		}
	}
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
			fmt.Println("Server: Client Connected")
			go handleConnection(clientCon, &counter)
			counter.m.Lock()
			counter.clientNum += 1
			counter.m.Unlock()
		}

	}
}
