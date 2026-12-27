// Manage TCP connections and send commands to the game logic
package server

// Load the packages used by this file
import (
	// Keep unread TCP bytes between calls to ReadString
	"bufio"
	// Convert between Go values and JSON bytes
	"encoding/json"
	// Format text and write it to a terminal or connection
	"fmt"
	// Use TCP connections and network addresses
	"net"
	// Trim, split or join text
	"strings"
	// Coordinate goroutines that share data
	"sync"
	// Use timed events and deadlines
	"time"

	// Use the world types and the YAML loader
	worldcreater "github.com/qa3boos/tap/server/worldcreater"
)

// Use this structure for one message in either direction
type Msg struct {
	// ping, command, response, event
	Type string
	// Store the command, reply or event text
	Body string
}

// Keep the reader and the server end of one connection together
type MsgReceiver struct {
	// Save partial or extra lines between reads
	reader *bufio.Reader
	// Store the connection. ReceiveMsg reads through the reader field
	con net.Conn
}

// Share one world between the connection handlers
type World struct {
	// Point to the loaded world and the live player data
	w *worldcreater.Config
	// Use one lock for operations that need exclusive access to this world
	mutex sync.Mutex
}

// Recognize these command names before looking for a handler
var commands = []string{"CONNECT", "LOOK", "MOVE", "CHAT", "TAKE", "DROP", "INVENTORY", "TALK",
	// ATTACK is listed here but has no case in execCommand yet.
	"ATTACK", "STATUS", "QUEST", "QUESTS", "WHO", "GROUP", "QUIT"}

// Check whether the first word names a known command
func is_cmd(s string) bool {
	// Compare the input with each name in the list
	for _, cmd := range commands {
		// Accept mixed case, such as move or MOVE
		if strings.ToUpper(s) == cmd {
			// Stop searching as soon as a match is found
			return true
		}
	}
	// None of the names matched
	return false
}

// Turn the command text into words and send it to the right handler
func handleCmd(p *worldcreater.Player, cmd string, world *World) (response string, err error) {
	// Remove spaces around the whole command
	cmd = strings.TrimSpace(cmd)
	// Split on whitespace. MOVE north becomes two words
	words := strings.Fields(cmd)
	// Check for an empty command before reading words[0], then check the command name.
	if len(words) == 0 || !is_cmd(words[0]) {
		// Prepare the reply for an unknown command
		response = Errors["INVALID_CMD"]
		// Return it without running a game action
		return
	}
	// Pass the player, words and shared world to the dispatcher
	response = execCommand(p, words, world)
	// Return the text to handleConnection
	return
}

// Select the function that implements the command
func execCommand(p *worldcreater.Player, words []string, world *World) (response string) {
	// Normalize only the command name, leaving its arguments alone
	words[0] = strings.ToUpper(words[0])
	// Choose a branch using the first word
	switch words[0] {
	// A client wants to register a name
	case "CONNECT":
		// Add this player to the world and the starting room
		response = connect(p, words, world)
	// The client asked to leave
	case "QUIT":
		// Remove the player and prepare the goodbye
		response = quit(p, words, world)
	// The player wants to inspect the current room
	case "LOOK":
		// Read the room using this player's location
		response = look(p, words, world)
	// The player wants to travel
	case "MOVE":
		// Check the exit and move this player between the room lists
		response = move(p, words, world)
	// The player wants the number of registered players
	case "WHO":
		// Count the entries in the shared player map
		response = who(words, world)
	// The player wants to see what they are carrying.
	case "INVENTORY":
		// Pass the player, the command words and the shared world to inventory.
		response = inventory(p, words, world)
	// The player wants to pick up an item.
	case "TAKE":
		// Check the floor and move one matching item into the player's bag.
		response = take(p, words, world)
	// The player wants to put an item back in the room.
	case "DROP":
		// Move one matching item from the player's bag to the current room.
		response = drop(p, words, world)
	// A group action follows the first word
	case "GROUP":
		// Let groupManage select the subcommand
		response = groupManage(p, words, world)
	// The next word chooses who should see the text
	case "CHAT":
		// Deliver the chat and get the sender's reply
		response = chatManage(p, words, world)
	// The player wants to see their stats
	case "STATUS":
		// Build the status reply from this player
		response = showStatus(p)
	// The player wants to talk to an NPC
	case "TALK":
		// Look for the NPC in the current room
		response = Talk(p, words, world)
	// The player requested the quest list
	case "QUESTS":
		// Read the shared list. This function receives no player
		response = questLists(world)
	// The player wants to start a quest
	case "QUEST":
		// Look for an available quest on the requested NPC
		response = getQuest(p, words, world)
		// case "FIGHT":
		// 	response = fight(p, words, world)
	}
	// Return the chosen reply. ATTACK still has no handler, so its reply is empty.
	return
}

// Write a server reply or event to the chosen connection
func sendMsg(con net.Conn, Type, Body string) {
	// Reserve space for the outgoing message
	var responseMsg Msg
	// Put the kind and text together
	responseMsg = Msg{Type: Type, Body: Body}
	// Convert the message into JSON bytes
	responseJson, err := json.Marshal(responseMsg)
	// Check whether encoding failed
	if err != nil {
		// Prepare a plain error message as a fallback
		responseJson = []byte("Error creating json server message" + Body + ".\n" + err.Error())
	}
	// Add the newline explicitly because Fprint does not add it. Write errors are ignored here
	fmt.Fprint(con, string(responseJson)+"\n")
}

// Read one incoming message on the server side
func ReceiveMsg(r MsgReceiver) (response Msg, err error) {
	// Wait for the newline that the client added
	s, err := r.reader.ReadString('\n')
	// Check for an incomplete line or a closed connection
	if err != nil {
		// Return the read error to handleConnection
		return
	}
	// Fill the named result with the incoming Type and Body
	err = json.Unmarshal([]byte(s), &response)
	// Return both the message and any decoding error
	return
}

// Handle one TCP connection and release its slot when the session ends.
func handleConnection(con net.Conn, slots <-chan struct{}, world *World) {
	// This player belongs to this connection and starts with an empty name
	var p worldcreater.Player
	// Keep the latest message read from this player
	var msg Msg

	// Free this connection's slot on every exit, even on a timeout.
	defer func() {
		// Close this player's connection
		con.Close()
		// Remove one token so a new connection can use this slot.
		<-slots
		// The parentheses complete the call that defer schedules for cleanup.
	}()

	// Keep the connection on the player so chat can reach this client
	p.Con = con
	// Create one buffered reader and reuse it for the whole session
	msgReceiver := MsgReceiver{bufio.NewReader(con), con}
	// Set the first read deadline to 15 seconds from now
	con.SetReadDeadline(time.Now().Add(15 * time.Second))
	// Send a greeting before the player registers a name
	sendMsg(con, "response", "OK hello proto=1")
	// Show this client's network address in the server terminal
	fmt.Printf("Client %s connected \n", con.RemoteAddr().String())
	// Process one game command per pass through the outer loop
	for {
		// Keep the error for this pass
		var err error
		// Read messages until one needs to go to the command handler
		for {
			// Read one complete line and decode its JSON
			msg, err = ReceiveMsg(msgReceiver)
			// Check for a read or decoding error
			if err != nil {
				// Check whether the error reports a network timeout
				if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
					// Record the address that missed its deadline
					fmt.Println("Client heartbeat timeout:", con.RemoteAddr())
					// Handle other read and decoding errors here
				} else {
					// Print the address and the reason for the disconnect
					fmt.Printf("Client %s disconnected abruptly.\nError: %s\n", con.RemoteAddr(), err)
				}
				// Use the normal player cleanup path even after a sudden disconnect
				quit(&p, []string{"quit"}, world)
				// End this handler and run the deferred connection cleanup
				return
			}
			// Check for the client's background ping
			if strings.TrimSpace(msg.Type) == "ping" {
				// Move the read deadline forward by 15 seconds. Normal commands skip this step
				con.SetReadDeadline(time.Now().Add(15 * time.Second))
				// Read another message without sending a pong
				continue
			}
			// Leave the inner loop with a message for the command handler
			break
		}
		// Use this connection's player to process the command text
		responseBody, err := handleCmd(&p, msg.Body, world)
		// Check whether command processing returned a Go error
		if err != nil {
			// Send the error to this connection if one was returned
			sendMsg(con, "response", "Error handling command: "+err.Error())
		}
		// Send the command reply back to the same client
		sendMsg(con, "response", responseBody)
		// Check whether QUIT just succeeded
		if responseBody == "OK bye" {
			// Record the normal disconnect
			fmt.Printf("Client %s disconnected \n", con.RemoteAddr().String())
			// Leave the outer loop so the deferred cleanup can run
			break
		}
	}
}

// Listen for connections and give each one its own handler
func StartServer(port int, clientCap int, config *worldcreater.Config) (err error) {
	// Check that at least one player can connect.
	if clientCap < 1 {
		// Stop before creating a channel with an invalid capacity.
		return fmt.Errorf("client capacity must be positive")
	}
	// Create a buffered channel with room for one token per allowed connection.
	slots := make(chan struct{}, clientCap)
	// Listen on this machine at the requested port
	listener, err := net.Listen("tcp", fmt.Sprintf("localhost:%d", port))
	// Check whether the OS could open the listening socket
	if err != nil {
		// Tell main why the listener could not start
		return err
	}
	// Create the shared world wrapper once before accepting players
	world := World{config, sync.Mutex{}}

	// Close the listener when StartServer returns
	defer listener.Close()
	// Tell the operator the server is ready
	fmt.Println("Server is up and running...")

	// Keep looking for new clients
	for {
		// Reserve a slot before Accept. When full, this goroutine sleeps until a handler releases one.
		slots <- struct{}{}
		// Wait for a TCP connection and keep the new socket for this client.
		clientCon, err := listener.Accept()
		// Check whether Accept failed
		if err != nil {
			// No handler was started. Return the reserved slot.
			<-slots
			// Print the reason on the server
			fmt.Println(err)
			// Try again instead of handling a failed connection
			continue
		}
		// Give every player the same world and mutex.
		go handleConnection(clientCon, slots, &world)
	}
}
