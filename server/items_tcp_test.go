// Run these checks inside the server package so they can call the command handlers.
package server

// Load the packages used in this file.
import (
	// Decode the server's JSON messages.
	"encoding/json"
	// Open local TCP connections for the test.
	"net"
	// Check prefixes and trim or join words.
	"strings"
	// Use Go's test helpers to check the results.
	"testing"
	// Limit how long a network operation may wait.
	"time"
)

// A client used only by this test. Each client reads one TCP connection.
type itemTestClient struct {
	// Keep the client side of the TCP connection.
	conn net.Conn
	// Reuse one decoder so bytes read ahead stay available for the next reply.
	in *json.Decoder
}

// Read one server response and return just its text.
func (c itemTestClient) read(t *testing.T) string {
	// Report test failures at the line that called this helper.
	t.Helper()
	// Reserve space for the type and body of the next message.
	var reply Msg
	// Decode one complete JSON message from the connection.
	if err := c.in.Decode(&reply); err != nil {
		// Stop this test and print the error.
		t.Fatal(err)
	}
	// Check that this message is a command response.
	if reply.Type != "response" {
		// Report the unexpected message type.
		t.Fatalf("expected a response, got %q", reply.Type)
	}
	// Return the text that the game client would display.
	return reply.Body
}

// Use loopback and a free port. This test never touches a running game.
func joinItemTest(t *testing.T, listener net.Listener, slots chan struct{}, world *World) itemTestClient {
	// Report test failures at the line that called this helper.
	t.Helper()
	// Connect to the local listener with a three-second limit.
	conn, err := net.DialTimeout("tcp", listener.Addr().String(), 3*time.Second)
	// Check whether the operation failed.
	if err != nil {
		// Stop this test and print the error.
		t.Fatal(err)
	}
	// Close this test socket even if a check fails.
	t.Cleanup(func() { conn.Close() })
	// Limit later reads and writes so a stalled server cannot hang this test.
	if err := conn.SetDeadline(time.Now().Add(30 * time.Second)); err != nil {
		// Stop this test and print the error.
		t.Fatal(err)
	}
	// Accept the server end of the connection we just opened.
	serverConn, err := listener.Accept()
	// Check whether the operation failed.
	if err != nil {
		// Stop this test and print the error.
		t.Fatal(err)
	}
	// Reserve one player slot before starting the handler.
	slots <- struct{}{}
	// Run the real server handler in a separate goroutine.
	go handleConnection(serverConn, slots, world)
	// Pair the socket with the decoder that will read its replies.
	c := itemTestClient{conn: conn, in: json.NewDecoder(conn)}
	// Read the greeting before sending any commands.
	if reply := c.read(t); reply != "OK hello proto=1" {
		// Show what the server sent instead of the expected greeting.
		t.Fatalf("unexpected welcome %q", reply)
	}
	// Return the connected client to the test.
	return c
}

// Run two real connection handlers sharing one game world.
func TestItemsTCP(t *testing.T) {
	// Ask the operating system for a free port on this machine.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	// Check whether the operation failed.
	if err != nil {
		// Stop this test and print the error.
		t.Fatal(err)
	}
	// Close the test listener when the test ends.
	defer listener.Close()
	// Load a fresh world so other tests cannot affect this one.
	world := newTakeWorld(t)
	// Allow two active connections in this test.
	slots := make(chan struct{}, 2)
	// Connect the first player and read the welcome message.
	a := joinItemTest(t, listener, slots, world)
	// Connect the second player to the same world.
	b := joinItemTest(t, listener, slots, world)

	// Send both commands on the same signal, then collect both replies.
	pair := func(cmdA, cmdB string) (string, string) {
		// Report test failures at the line that called this helper.
		t.Helper()
		// Create a signal that both requests can wait on.
		start := make(chan struct{})
		// Copy the sockets now because the test swaps the clients after each round.
		connA, connB := a.conn, b.conn
		// Wait for the start signal, then send player A's command.
		go func() { <-start; sendMsg(connA, "command", cmdA) }()
		// Use the same start signal to send player B's command.
		go func() { <-start; sendMsg(connB, "command", cmdB) }()
		// Release both goroutines with one signal.
		close(start)
		// Return A's reply first even if B finished earlier.
		return a.read(t), b.read(t)
	}
	// Run two commands and compare both replies with their expected values.
	expect := func(cmdA, cmdB, wantA, wantB string) {
		// Report test failures at the line that called this helper.
		t.Helper()
		// Send the two commands together.
		x, y := pair(cmdA, cmdB)
		// Check each reply against the correct player.
		if x != wantA || y != wantB {
			// Print the command pair and both replies on failure.
			t.Fatalf("%s and %s: got %q, %q. Want %q, %q", cmdA, cmdB, x, y, wantA, wantB)
		}
	}
	// Ask both clients what should be on the forest floor.
	floor := func(wantHerb bool) {
		// Report test failures at the line that called this helper.
		t.Helper()
		// Send LOOK from both connections.
		x, y := pair("LOOK", "LOOK")
		// Check each player's view of the same room.
		for _, body := range []string{x, y} {
			// Keep only the list of item IDs from the room description.
			var room struct{ Items []string }
			// Check the success prefix before decoding the JSON that follows it.
			if !strings.HasPrefix(body, "OK ") || json.Unmarshal([]byte(body[3:]), &room) != nil {
				// Show the reply if the room description is malformed.
				t.Fatalf("invalid LOOK response %q", body)
			}
			// Expect exactly one herb on the floor or no items at all.
			if (wantHerb && (len(room.Items) != 1 || room.Items[0] != "herb")) || (!wantHerb && len(room.Items) != 0) {
				// Print the actual list of items if the count or ID is wrong.
				t.Fatalf("unexpected floor %v", room.Items)
			}
		}
	}

	// Save the reply for an empty bag.
	const empty = "OK []"
	// Save the reply for a bag holding one herb.
	const held = `OK ["herb"]`
	// Register the two players with different names.
	expect("CONNECT Oweidat", "CONNECT Kanan", "OK connected", "OK connected")
	// Move both players into the same forest.
	expect("MOVE north", "MOVE north", "OK room=dark_forest", "OK room=dark_forest")
	// Check that both players see the herb.
	floor(true)
	// Let A take the herb while B checks an empty bag.
	expect("TAKE herb", "INVENTORY", "OK taken=herb", empty)
	// Verify that only A owns the herb.
	expect("INVENTORY", "INVENTORY", held, empty)
	// Confirm that the herb left the room.
	floor(false)

	// Reverse the direction of the transfer after each successful round.
	const rounds = 100
	// Count how often the new owner succeeds on the first try.
	immediate := 0
	// Repeat the transfer to exercise different command orders.
	for i := 0; i < rounds; i++ {
		// Let A drop the herb at the same time B tries to take it.
		x, y := pair("DROP herb", "TAKE herb")
		// Check that the current owner could always drop the herb.
		if x != "OK dropped=herb" {
			// Show the failed DROP reply.
			t.Fatalf("DROP: %s", x)
		}
		// Decide what happened based on B's reply.
		switch y {
		// Handle the case where the server processed DROP first.
		case "OK taken=herb":
			// Count a handoff that needed no retry.
			immediate++
		// Handle the case where B looked for the herb before A dropped it.
		case "ERR 404 ITEM_NOT_FOUND":
			// Confirm both bags are empty after DROP finishes.
			expect("INVENTORY", "INVENTORY", empty, empty)
			// Check that the herb is waiting on the floor.
			floor(true)
			// Try TAKE again now that the room contains the herb.
			expect("INVENTORY", "TAKE herb", empty, "OK taken=herb")
		// Reject any reply outside those two valid outcomes.
		default:
			// Show the unexpected TAKE reply.
			t.Fatalf("TAKE: %s", y)
		}
		// Check that B now has the only copy.
		expect("INVENTORY", "INVENTORY", empty, held)
		// Confirm that neither player can see a second copy on the floor.
		floor(false)
		// Swap roles so the new owner drops the herb in the next round.
		a, b = b, a
	}
	// If both try to drop the same herb, only the owner can succeed.
	expect("DROP herb", "DROP herb", "OK dropped=herb", "ERR 404 ITEM_NOT_IN_INVENTORY")
	// Confirm that both players finish with empty bags.
	expect("INVENTORY", "INVENTORY", empty, empty)
	// Check that exactly one herb remains in the forest.
	floor(true)
	// Close both sessions with the normal QUIT command.
	expect("QUIT", "QUIT", "OK bye", "OK bye")
	// Show how many rounds needed a second TAKE.
	t.Logf("%d TCP transfers. DROP first: %d. TAKE first, then retry: %d.", rounds, immediate, rounds-immediate)
}
