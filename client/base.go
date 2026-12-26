// Keep the TCP code here so the interface can call it
package client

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

	// Reuse the server's Msg type for the two fields on the wire
	"github.com/qa3boos/tap/server"
)

// Keep one connection, its write lock and its reader together
type ConMutex struct {
	// Use this end of the TCP connection to write or close
	Con net.Conn
	// Let only one sender write a message at a time
	Cmutex sync.Mutex
	// Reuse this reader so it keeps bytes read ahead for the next line
	Reader *bufio.Reader
}

// Open a connection and return its shared state or an error
func InitiateClient(port int) (*ConMutex, error) {
	// Build the local address and ask the OS to connect to it
	con, err := net.Dial("tcp", fmt.Sprintf("localhost:%d", port))
	// Check whether the TCP connection failed
	if err != nil {
		// Return the reason without creating a reader
		return nil, err
	}
	// Create one shared struct and keep a pointer to it
	conM := &ConMutex{
		// Save the connection returned by Dial
		Con: con,
		// Prepare a reader on the same connection. Reading starts later
		Reader: bufio.NewReader(con),
	}
	// Give the caller the pointer and report success
	return conM, nil
}

// Send one message. The return value describes the write
func SendMsg(conM *ConMutex, Type string, Body string) error {
	// Wait until the heartbeat or keyboard sender has finished writing
	conM.Cmutex.Lock()
	// Release the write lock when SendMsg returns
	defer conM.Cmutex.Unlock()
	// Put the message kind and text in one Go value
	msg := server.Msg{Type: Type, Body: Body}
	// Encode both fields as JSON bytes. This line ignores the encoding error
	msgJson, _ := json.Marshal(msg)
	// Write the JSON text to TCP and add a newline. Ignore the byte count
	_, err := fmt.Fprintln(conM.Con, string(msgJson))
	// Return the write error. A separate function reads the server reply
	return err
}

// Read one incoming message and return both response and err
func ReceiveMsg(conM *ConMutex) (response server.Msg, err error) {
	// Wait for a complete line or a read error, such as EOF
	s, err := conM.Reader.ReadString('\n')
	// Check whether the read failed or the connection ended
	if err != nil {
		// Return the read error before trying to decode a partial line
		return
	}
	// Remove spaces and the newline around the JSON text
	s = strings.TrimSpace(s)
	// Decode the JSON into response.Type and response.Body using its address
	err = json.Unmarshal([]byte(s), &response)
	// Return the message and any decoding error to the receive loop
	return
}
