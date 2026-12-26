// Connect the terminal interface to the network client
package tui

// Load the packages used by this file
import (
	// Let the UI tell the heartbeat to stop
	"context"
	// Format text and write it to a terminal or connection
	"fmt"
	// Coordinate goroutines that share data
	"sync"
	// Use timed events and deadlines
	"time"

	// Use tea as the short name for the terminal UI library
	tea "charm.land/bubbletea/v2"
	// Use the shared client connection and its send and receive functions
	"github.com/qa3boos/tap/client"
)

// Keep sending pings until the UI cancels this task or a write fails
func heartbeat(conM *client.ConMutex, ctx context.Context, p *tea.Program) {
	// Create one timer that sends a tick every five seconds
	ticker := time.NewTicker(5 * time.Second)
	// Stop future ticks when heartbeat returns
	defer ticker.Stop()

	// Keep waiting for the next event
	for {
		// Wait until either channel is ready
		select {
		// The UI called cancel, so the context's Done channel closed
		case <-ctx.Done():
			// Leave heartbeat and run the deferred timer cleanup
			return
		// A tick arrived. We only need the signal, so ignore its timestamp
		case <-ticker.C:
			// Send a ping with an empty body over the existing connection
			err := client.SendMsg(conM, "ping", "")
			// Check whether the write failed
			if err != nil {
				// Send the error to the UI so it can tell the player the heartbeat failed.
				p.Send(fmt.Errorf("heartbeat failed: %w", err))
				// Stop the heartbeat after a failed write
				return
			}
		}
	}
}

// Start the terminal session and clean up when the UI exits
func InitiateCLI(port int) {
	// Get the connection, lock and reader from client/base.go
	conM, err := client.InitiateClient(port)
	// Check whether the client could connect
	if err != nil {
		// Print the connection error in this terminal
		fmt.Println("Error initiating client:", err)
		// Leave before starting any goroutines
		return
	}
	// Create the UI first so both background tasks can safely send messages to it.
	p := tea.NewProgram(initialModel(conM))
	// Get a cancellation signal and the function that triggers it
	ctx, cancel := context.WithCancel(context.Background())
	// Create a counter for tasks we plan to wait for
	var wg sync.WaitGroup
	// Count the two tasks we need to wait for, the heartbeat and the reader.
	wg.Add(2)

	// Start the heartbeat task while the main goroutine continues
	go func() {
		// Decrease the counter when this goroutine finishes
		defer wg.Done()
		// Run the heartbeat. It returns on cancellation or a send error
		heartbeat(conM, ctx, p)
		// The parentheses call this function in the goroutine started by go.
	}()
	// Start a separate task that listens for messages from the server
	go func() {
		// Mark this task as finished when it returns.
		defer wg.Done()
		// Keep reading even when the player is not typing
		for {
			// Wait for one response or event from the server
			response, err := client.ReceiveMsg(conM)
			// Check for a closed connection, a read error or invalid JSON
			if err != nil {
				// Pass the error to the local UI so Update can show it
				p.Send(err)
				// Leave the receive loop. The UI may still be running
				break
			}
			// Give the decoded message to Bubble Tea on this device
			p.Send(response)
			// Check for the server's final reply to QUIT
			if response.Body == "OK bye" {
				// Stop reading after forwarding the goodbye to the UI
				break
			}
		}
		// This call runs the receive loop in its own goroutine.
	}()
	// Run the same program the reader and the heartbeat send messages to.
	RunProgram(p)
	// Ask the heartbeat to stop after the UI returns
	cancel()
	// Close TCP. This also releases a blocked network read
	conM.Con.Close()
	// Wait for both tasks to call Done before ending the client.
	wg.Wait()
}
