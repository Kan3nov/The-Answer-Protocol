package server

import (
	"bufio"
	"fmt"
	"net"
	"slices"
	"strings"
	"sync"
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
	if !is_cmd(words[0]) {
		response = "ERR 101 INVALID_CMD"
		return
	}
	response = execCommand(p, words)
	return
}

func connect(p *Player, words []string) string {
	if len(words) != 2 {
		return "ERR 102 INVALID_ARGS"
	}
	if slices.Contains(names, words[1]) {
		return "ERR 201 NAME_IN_USE"
	}
	if p.name != "" {
		return "ERR 202 ALREADY_CONNECTED"
	}
	names = append(names, words[1])
	p.name = words[1]
	return "Ok connected"
}

func quit(p *Player, words []string) string {
	if len(words) != 1 {
		return "ERR 102 INVALID_ARGS"
	}
	idx := slices.Index(names, p.name)
	names = slices.Delete(names, idx, idx+1)
	return "OK bye"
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

	reader := bufio.NewReader(con)
	fmt.Fprint(con, "OK hello proto=1\n")
	fmt.Printf("Client %s connected \n", con.RemoteAddr().String())
	for {
		msg, err := reader.ReadString('\n')
		if err != nil {
			fmt.Fprint(con, "Error handling command:", err)
		}
		response, err := handleMsg(&p, msg)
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
			counter.clientNum += 1
		}
	}
}
