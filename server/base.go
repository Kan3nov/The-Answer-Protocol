package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	worldcreater "github.com/qa3boos/tap/server/worldcreater"
)

const (
	MAXCMD = 10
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
	"ATTACK", "STATUS", "QUEST", "QUESTS", "WHO", "GROUP", "QUIT", "FIGHT", "INSPECT"}

var logInfo *log.Logger
var logWarn *log.Logger
var logErr *log.Logger

func initLogs() {
	logfile, _ := os.Create("tap.log")
	logInfo = log.New(logfile, "[INFO]", log.Ltime)
	logWarn = log.New(logfile, "[WARN]", log.Ltime)
	logErr = log.New(logfile, "[ERRO]", log.Ltime)
}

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
	if (len(words) == 0 || !is_cmd(words[0])) && !p.InFight {
		response = Errors["INVALID_CMD"]
		return
	}
	response = execCommand(p, words, world)
	return
}

func execCommand(p *worldcreater.Player, words []string, world *World) (response string) {
	words[0] = strings.ToUpper(words[0])
	if !p.InFight {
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
		case "INSPECT":
			response = inspect(p, words)
		}
	} else {
		response = handleFightCmd(words, p, world)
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
	logInfo.Printf("Server response to client %s: %s\n", con.RemoteAddr(), string(responseJson))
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

func spamCheck(addr net.Addr, cmdNum *int) {
	spamChecker := time.NewTicker(time.Second * 5)
	for range spamChecker.C {
		if *cmdNum >= 10 {
			logWarn.Printf("Connection [ip: %s] has submitted more than 9 commands in the last 5 seconds\n",
				addr)
		}
		*cmdNum = 0
	}
}

func handleConnection(con net.Conn, slots <-chan struct{}, world *World) {
	var p worldcreater.Player
	var msg Msg
	var cmdNum int
	defer func() {
		con.Close()
		<-slots
	}()
	go spamCheck(con.RemoteAddr(), &cmdNum) // to detect and log spamming clients.
	p.Con = con
	msgReceiver := MsgReceiver{bufio.NewReader(con), con}
	con.SetReadDeadline(time.Now().Add(15 * time.Second))
	sendMsg(con, "response", "OK hello proto=1")
	logInfo.Printf("Client %s connected\n", con.RemoteAddr().String())
	for {
		var err error
		for {
			msg, err = ReceiveMsg(msgReceiver)
			if err != nil {
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					logErr.Printf("Client %s disconnected due to heartbeat timeout.\n", con.RemoteAddr())
				} else if err == io.EOF {
					logErr.Printf("Client %s disconnected abruptly.\n", con.RemoteAddr())
				} else {
					logErr.Printf("Client %s disconnected abruptly. Error: %s\n", con.RemoteAddr(), err)
				}
				quit(&p, []string{"quit"}, world)
				return
			} else if msg.Type != "ping" {
				logInfo.Printf("Client [ip: %s] [name: %s] [cmd: %s]", con.RemoteAddr(), p.Name, msg.Body)
			}
			if strings.TrimSpace(msg.Type) == "ping" {
				con.SetReadDeadline(time.Now().Add(15 * time.Second))
				continue
			}
			break
		}
		responseBody, err := handleCmd(&p, msg.Body, world)
		cmdNum++
		if err != nil {
			sendMsg(con, "response", "Error handling command: "+err.Error())
		}
		sendMsg(con, "response", responseBody)
		if responseBody == "OK bye" {
			logInfo.Printf("Client %s disconnected gracefully\n", con.RemoteAddr().String())
			break
		}
	}
}

func StartServer(port int, clientCap int, config *worldcreater.Config) (err error) {
	initLogs()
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
	logInfo.Println("Server is up and running...")
	for {
		slots <- struct{}{}
		clientCon, err := listener.Accept()
		if err != nil {
			<-slots
			logErr.Println((err))
			continue
		}
		go handleConnection(clientCon, slots, &world)
	}
}
