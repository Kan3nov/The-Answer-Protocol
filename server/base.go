// Manage TCP connections and send commands to the game logic
package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	worldcreater "github.com/qa3boos/tap/server/worldcreater"
)

type Msg struct {
	Type string
	Body string
}

type Action struct {
	Qtype  worldcreater.QuestType
	Name   string
	Status bool
}

type MsgReceiver struct {
	reader *bufio.Reader
	con    net.Conn
}

type World struct {
	W     *worldcreater.Config
	Mutex sync.Mutex
}

var commands = []string{"CONNECT", "LOOK", "MOVE", "CHAT", "TAKE", "DROP", "INVENTORY", "TALK",
	"ATTACK", "STATUS", "QUEST", "QUESTS", "WHO", "GROUP", "QUIT", "FIGHT"}

func is_cmd(s string) bool {
	for _, cmd := range commands {
		if strings.ToUpper(s) == cmd {
			return true
		}
	}
	return false
}

func handleCmd(p *worldcreater.Player, cmd string, world *World) (response string, err error) {
	cmd = strings.TrimSpace(cmd)
	words := strings.Fields(cmd)
	if len(words) == 0 || !is_cmd(words[0]) {
		response = Errors["INVALID_CMD"]
		return
	}
	response = execCommand(p, words, world)
	return
}

func execCommand(p *worldcreater.Player, words []string, world *World) (response string) {
	words[0] = strings.ToUpper(words[0])
	switch words[0] {
	case "CONNECT":
		response = connect(p, words, world)
	case "QUIT":
		response = quit(p, words, world)
	case "LOOK":
		response = look(p, words, world)
	case "MOVE":
		response = move(p, words, world)
	case "WHO":
		response = who(words, world)
	case "INVENTORY":
		response = inventory(p, words, world)
	case "TAKE":
		response = take(p, words, world)
	case "DROP":
		response = drop(p, words, world)
	case "GROUP":
		response = groupManage(p, words, world)
	case "CHAT":
		response = chatManage(p, words, world)
	case "STATUS":
		response = showStatus(p)
	case "TALK":
		response = Talk(p, words, world)
	case "QUESTS":
		response = questLists(p, world)
	case "QUEST":
		response = getQuest(p, words, world)
	case "FIGHT":
		response = fight(p, words, world)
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

func handleConnection(con net.Conn, slots <-chan struct{}, world *World) {
	var p worldcreater.Player
	var msg Msg
	defer func() {
		con.Close()
		<-slots
	}()
	p.Con = con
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
				quit(&p, []string{"quit"}, world)
				return
			}
			if strings.TrimSpace(msg.Type) == "ping" {
				con.SetReadDeadline(time.Now().Add(15 * time.Second))
				continue
			}
			break
		}
		responseBody, err := handleCmd(&p, msg.Body, world)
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

func StartServer(port int, clientCap int, config *worldcreater.Config) (err error) {
	if clientCap < 1 {
		return fmt.Errorf("client capacity must be positive")
	}
	slots := make(chan struct{}, clientCap)
	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	if err != nil {
		return err
	}
	world := World{config, sync.Mutex{}}
	defer listener.Close()
	fmt.Println("Server is up and running...")
	for {
		slots <- struct{}{}
		clientCon, err := listener.Accept()
		if err != nil {
			<-slots
			fmt.Println(err)
			continue
		}
		go handleConnection(clientCon, slots, &world)
	}
}
