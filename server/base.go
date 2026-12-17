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
	Type string // ping, command, response, event
	Body string
}

type clientCount struct {
	m         sync.Mutex
	clientNum int
}

type MsgReceiver struct {
	reader *bufio.Reader
	con    net.Conn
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

func handleCmd(p *Player, cmd string) (response string, err error) {
	cmd = strings.TrimSpace(cmd)
	words := strings.Fields(cmd)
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

func sendMsg(con net.Conn, Type, Body string) {
	var responseMsg Msg
	responseMsg = Msg{Type: Type, Body: Body}
	responseJson, err := json.Marshal(responseMsg)
	if err != nil {
		responseJson = []byte("Error creating json server message" + Body + ".\n" + err.Error())
	}
	fmt.Fprint(con, string(responseJson)+"\n")
}

func ReceiveMsg(r MsgReceiver) (response Msg, err error) {
	s, err := r.reader.ReadString('\n')
	if err != nil {
		return
	}
	err = json.Unmarshal([]byte(s), &response)
	return
}

func handleConnection(con net.Conn, counter *clientCount) {
	var p Player
	var msg Msg

	defer func() {
		counter.m.Lock()
		counter.clientNum--
		counter.m.Unlock()
		con.Close()
	}()

	msgReceiver := MsgReceiver{bufio.NewReader(con), con}
	con.SetReadDeadline(time.Now().Add(15 * time.Second))
	sendMsg(con, "response", "OK hello proto=1")
	fmt.Printf("Client %s connected \n", con.RemoteAddr().String())
	for {
		var err error
		for {
			msg, err = ReceiveMsg(msgReceiver)
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					fmt.Println("Client heartbeat timeout:", con.RemoteAddr())
				} else {
					fmt.Printf("Client %s disconnected abruptly.\nError: %s\n", con.RemoteAddr(), err)
				}
				quit(&p, []string{"quit"})
				return
			}
			if strings.TrimSpace(msg.Type) == "ping" {
				con.SetReadDeadline(time.Now().Add(15 * time.Second))
				continue
			}
			break
		}
		responseBody, err := handleCmd(&p, msg.Body)
		if err != nil {
			sendMsg(con, "response", "Error handling command: "+err.Error())
		}
		sendMsg(con, "response", responseBody)
		if responseBody == "OK bye" {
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
