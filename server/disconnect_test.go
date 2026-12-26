// Run these checks inside the server package so they can call the command handlers.
package server

// Load the packages used in this file.
import (
	// Open local TCP connections for the test.
	"net"
	// Compare or sort slices in these checks.
	"slices"
	// Use Go's test helpers to check the results.
	"testing"
	// Limit how long a network operation may wait.
	"time"

	// Use wc as a short name for the game types and the YAML loader.
	wc "github.com/qa3boos/tap/server/worldcreater"
)

// Check that an old connection cannot drop the same items twice.
func TestQuitDropsItemsOnce(t *testing.T) {
	// Create a new world and a player for this test.
	world := newTakeWorld(t)
	// Keep the player pointer so we can check the bag after QUIT.
	a := &wc.Player{}
	// Register a name in the village.
	checkGameReply(t, world, a, "CONNECT Oweidat", "OK connected")
	// Enter the forest.
	checkGameReply(t, world, a, "MOVE north", "OK room=dark_forest")
	// Pick up the herb by ID before leaving the forest.
	checkGameReply(t, world, a, "TAKE herb", "OK taken=herb")
	// Carry the herb to the cave.
	checkGameReply(t, world, a, "MOVE east", "OK room=abandoned_cave")
	// Pick up a second item by ID.
	checkGameReply(t, world, a, "TAKE rare_crystal", "OK taken=rare_crystal")
	// Create a group that should disappear when its only member leaves.
	checkGameReply(t, world, a, "GROUP CREATE Explorers", "OK group=Explorers")
	// Reject extra words without dropping anything.
	checkGameReply(t, world, a, "QUIT later", "ERR 102 INVALID_ARGS")
	// Both items must still be in the bag.
	checkGameReply(t, world, a, "INVENTORY", `OK ["herb","rare_crystal"]`)
	// End the session and move the two items to the cave.
	checkGameReply(t, world, a, "QUIT", "OK bye")
	// Check that the old player no longer owns anything or belongs to a group.
	if a.Is_connected || len(a.Inventory) != 0 || a.Group != "" || len(world.w.Groups) != 0 {
		// Show which part of the player state survived.
		t.Fatalf("cleanup failed for player %+v", a)
	}
	// A new session may reuse the same name.
	next := &wc.Player{}
	// Register the replacement player.
	checkGameReply(t, world, next, "CONNECT Oweidat", "OK connected")
	// Simulate another cleanup attempt from the old session.
	checkGameReply(t, world, a, "QUIT", "OK bye")
	// The replacement player must still be registered.
	if world.w.Players[next.Name] != next {
		// Report a stale session deleting a newer one.
		t.Fatal("old connection removed the new player")
	}
	// Read the room where the old session ended.
	room := world.w.World.Locations["abandoned_cave"]
	// Expect the original ore and one copy of each returned item.
	if len(room.Players) != 0 || !slices.Equal(room.Items, []string{"iron_ore", "herb", "rare_crystal"}) {
		// Print the floor to help diagnose a lost or duplicated item.
		t.Fatalf("unexpected cave after QUIT: %+v", room)
	}
}

// Close a live TCP socket without QUIT and let a second player pick up the herb.
func TestDisconnectReturnsHerb(t *testing.T) {
	// Use a free port on this machine.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	// Check that the test can open its own port.
	if err != nil {
		// Stop before creating a client if the port failed.
		t.Fatal(err)
	}
	// Close the test listener when the test ends.
	defer listener.Close()
	// Let both clients use the same world.
	world := newTakeWorld(t)
	// Reserve room for two active connections.
	slots := make(chan struct{}, 2)
	// Connect Oweidat and read the server greeting.
	a := joinItemTest(t, listener, slots, world)
	// Connect Kanan to the same server.
	b := joinItemTest(t, listener, slots, world)
	// Send one command and check its exact response.
	run := func(c itemTestClient, command, expected string) {
		// Point failures at the line that called this helper.
		t.Helper()
		// Use the same message type as the terminal interface.
		sendMsg(c.conn, "command", command)
		// Read the reply before sending the next command.
		if got := c.read(t); got != expected {
			// Print the command and both versions of its reply.
			t.Fatalf("%s returned %q, want %q", command, got, expected)
		}
	}
	// Register Oweidat.
	run(a, "CONNECT Oweidat", "OK connected")
	// Register Kanan.
	run(b, "CONNECT Kanan", "OK connected")
	// Move Oweidat into the forest.
	run(a, "MOVE north", "OK room=dark_forest")
	// Put Kanan in the same room.
	run(b, "MOVE north", "OK room=dark_forest")
	// Let Oweidat take the only herb.
	run(a, "TAKE herb", "OK taken=herb")
	// Close the socket without sending a QUIT command.
	a.conn.Close()
	// Wait for the connection handler to finish cleanup.
	select {
	// A free slot means the departing player has been removed.
	case slots <- struct{}{}:
		// Release the slot we just used to check for completion.
		<-slots
	// Fail instead of waiting forever if the lock was not released.
	case <-time.After(3 * time.Second):
		// A timeout here suggests a deadlock or a missed cleanup.
		t.Fatal("server did not release the disconnected player's slot")
	}
	// Only Kanan should be online.
	run(b, "WHO", "OK players=1")
	// Take the herb that Oweidat left behind.
	run(b, "TAKE herb", "OK taken=herb")
	// The room must not contain a second copy.
	run(b, "TAKE herb", "ERR 404 ITEM_NOT_FOUND")
	// Check the ID that the server stored in Kanan's bag.
	run(b, "INVENTORY", `OK ["herb"]`)
	// Drop the recovered herb by its ID.
	run(b, "DROP herb", "OK dropped=herb")
	// The bag should be empty again.
	run(b, "INVENTORY", "OK []")
	// End the remaining session normally.
	run(b, "QUIT", "OK bye")
}
