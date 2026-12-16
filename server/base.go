package server

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

type Player struct {
	name string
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

func handleMsg(p *Player, msg string) (response string, err error) {
	msg = strings.TrimSpace(msg)
	words := strings.Fields(msg)
	fmt.Println(words)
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
	defer func(){
		counter.m.Lock()
		counter.clientNum--
		counter.m.Unlock()
		con.Close()
	}()

	reader := bufio.NewReader(con)
	con.SetReadDeadline(time.Now().Add(15 * time.Second))
	fmt.Fprint(con, "OK hello proto=1\n")
	fmt.Printf("Client %s connected \n", con.RemoteAddr().String())
	var msg strings.Builder
	for {
		for {
			buff, err := reader.ReadString('\n')
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					fmt.Println("Client heartbeat timeout:", con.RemoteAddr())
				} else {
					fmt.Println("Client disconnected:", con.RemoteAddr(), err)
			}
			return
			}
			if strings.TrimSpace(buff) == `{"type":"PING"}` {
			con.SetReadDeadline(time.Now().Add(15 * time.Second))
			continue
			}
			msg.WriteString(buff)
			if err == nil {
				break
			}
		}
		response, err := handleMsg(&p, msg.String())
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
