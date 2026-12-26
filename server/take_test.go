// Run these checks inside the server package so they can call the command handlers.
package server

// Load the packages used in this file.
import (
	// Compare or sort slices in these checks.
	"slices"
	// Use Go's test helpers to check the results.
	"testing"

	// Use wc as a short name for the game types and the YAML loader.
	wc "github.com/qa3boos/tap/server/worldcreater"
)

// Load a separate copy of the game world for each test.
func newTakeWorld(t *testing.T) *World {
	// Report test failures at the line that called this helper.
	t.Helper()
	// Read the room and item definitions from the game file.
	config, err := wc.LoadConfig("config/config.yaml")
	// Check whether the operation failed.
	if err != nil {
		// Stop this test and print the error.
		t.Fatal(err)
	}
	// Return a world with fresh maps and a new mutex.
	return &World{w: config}
}

// Use the same command parser as the real server.
func checkGameReply(t *testing.T, world *World, p *wc.Player, cmd, want string) {
	// Report test failures at the line that called this helper.
	t.Helper()
	// Send the test command through the normal game dispatcher.
	got, err := handleCmd(p, cmd, world)
	// Check for an error or a reply that differs from the expected text.
	if err != nil || got != want {
		// Include the command and both replies in the failure message.
		t.Fatalf("%s: got %q, want %q, error %v", cmd, got, want, err)
	}
}

// Test the complete path from CONNECT to picking up two different items.
func TestTakeInGame(t *testing.T) {
	// Load a fresh world so other tests cannot affect this one.
	world := newTakeWorld(t)
	// Create a player with an empty bag and no registered name.
	p := &wc.Player{}
	// Require a registered player before using TAKE herb.
	checkGameReply(t, world, p, "TAKE herb", "ERR 203 USER_NOT_CONNECTED")
	// Register Oweidat in the starting village.
	checkGameReply(t, world, p, "CONNECT Oweidat", "OK connected")
	// Reject the wrong argument count in TAKE.
	checkGameReply(t, world, p, "TAKE", "ERR 102 INVALID_ARGS")
	// Reject the wrong argument count in TAKE herb sword.
	checkGameReply(t, world, p, "TAKE herb sword", "ERR 102 INVALID_ARGS")
	// Verify that TAKE herb cannot pick up an unavailable item.
	checkGameReply(t, world, p, "TAKE herb", "ERR 404 ITEM_NOT_FOUND")
	// Move into the forest where the herb grows.
	checkGameReply(t, world, p, "MOVE north", "OK room=dark_forest")
	// Verify that TAKE iron_sword cannot pick up an unavailable item.
	checkGameReply(t, world, p, "TAKE iron_sword", "ERR 404 ITEM_NOT_FOUND")
	// Check that the bag is empty.
	checkGameReply(t, world, p, "INVENTORY", "OK []")

	// Index zero is valid. A repeated TAKE must not duplicate the herb.
	checkGameReply(t, world, p, "  take   herb ", "OK taken=herb")
	// Verify that TAKE herb cannot pick up an unavailable item.
	checkGameReply(t, world, p, "TAKE herb", "ERR 404 ITEM_NOT_FOUND")
	// Check the list of IDs and their order in the bag.
	checkGameReply(t, world, p, "INVENTORY", `OK ["herb"]`)
	// Check that taking the only herb left no items in the forest.
	if len(world.w.World.Locations["dark_forest"].Items) != 0 {
		// Report that a second copy is still on the floor.
		t.Fatal("herb is still in the forest")
	}

	// In the cave the crystal is at index one. The ore must stay on the floor.
	checkGameReply(t, world, p, "MOVE east", "OK room=abandoned_cave")
	// Pick up rare_crystal and check the success reply.
	checkGameReply(t, world, p, "TAKE rare_crystal", "OK taken=rare_crystal")
	// Check the list of IDs and their order in the bag.
	checkGameReply(t, world, p, "INVENTORY", `OK ["herb","rare_crystal"]`)
	// Check that the cave still contains only its original ore.
	if !slices.Equal(world.w.World.Locations[p.Location].Items, []string{"iron_ore"}) {
		// Fail if the command changed an unrelated item.
		t.Fatal("the cave should still contain the iron ore")
	}
}

// A broken or unavailable definition must never remove an item from a room.
func TestTakeUnavailable(t *testing.T) {
	// Test three reasons why an item might be unavailable.
	for _, problem := range []string{"missing", "nil", "not_obtainable"} {
		// Run each case separately so the failure identifies the cause.
		t.Run(problem, func(t *testing.T) {
			// Load a fresh world so other tests cannot affect this one.
			world := newTakeWorld(t)
			// Start a connected player in the room that contains the herb.
			p := &wc.Player{Is_connected: true, Location: "dark_forest"}
			// Change only this test's in-memory copy of the definitions.
			switch problem {
			// Simulate a room that refers to an unknown ID.
			case "missing":
				// Remove the herb from the item catalog.
				delete(world.w.Items, "herb")
			// Test a valid map key with a missing value.
			case "nil":
				// Leave the key in place and clear its pointer.
				world.w.Items["herb"] = nil
			// Test an item that the player may see but cannot pick up.
			case "not_obtainable":
				// Disable picking up the herb in this test world.
				world.w.Items["herb"].Obtainable = false
			}
			// Verify that TAKE herb cannot pick up an unavailable item.
			checkGameReply(t, world, p, "TAKE herb", "ERR 404 ITEM_NOT_FOUND")
			// Check that the rejected action left the bag empty and the herb in place.
			if len(p.Inventory) != 0 || !slices.Equal(world.w.World.Locations[p.Location].Items, []string{"herb"}) {
				// Report an unwanted change after a failed command.
				t.Fatal("a failed TAKE changed the inventory or room")
			}
		})
	}
}

// Both players share one world and compete for one herb.
func TestTakeTogether(t *testing.T) {
	// Load a fresh world so other tests cannot affect this one.
	world := newTakeWorld(t)
	// Create two independent players with empty bags.
	a, b := &wc.Player{}, &wc.Player{}
	// Register Oweidat in the starting village.
	checkGameReply(t, world, a, "CONNECT Oweidat", "OK connected")
	// Register Kanan in the starting village.
	checkGameReply(t, world, b, "CONNECT Kanan", "OK connected")
	// Move into the forest where the herb grows.
	checkGameReply(t, world, a, "MOVE north", "OK room=dark_forest")
	// Move into the forest where the herb grows.
	checkGameReply(t, world, b, "MOVE north", "OK room=dark_forest")

	// Repeat the same contest one thousand times.
	const rounds = 1000
	// Count the rounds in which Oweidat takes the herb.
	oweidatWins := 0
	// Give both players a fresh chance in each round.
	for round := 1; round <= rounds; round++ {
		// Reset the two bags and put exactly one herb on the floor.
		a.Inventory, b.Inventory = nil, nil
		// Get a copy of the forest room from the map.
		room := world.w.World.Locations["dark_forest"]
		// Put just one herb on the floor.
		room.Items = []string{"herb"}
		// Store the new slice in the world before starting either player.
		world.w.World.Locations["dark_forest"] = room

		// Wait for the same start signal in both goroutines.
		start := make(chan struct{})
		// Prepare a function for each player to try the same TAKE.
		tryTake := func(p *wc.Player, reply chan string) {
			// Wait until both workers have been started.
			<-start
			// Run TAKE and return this player's reply through the channel.
			reply <- take(p, []string{"TAKE", "herb"}, world)
		}
		// Keep each result in a separate channel.
		resultA, resultB := make(chan string), make(chan string)
		// Start Oweidat's attempt.
		go tryTake(a, resultA)
		// Start Kanan's attempt.
		go tryTake(b, resultB)
		// Release both goroutines with one signal.
		close(start)

		// Wait for both replies before inspecting the bags or starting again.
		replyA, replyB := <-resultA, <-resultB
		// Define the expected response for the winner.
		const success = "OK taken=herb"
		// Define the expected response for the other player.
		const missing = "ERR 404 ITEM_NOT_FOUND"
		// Check the two possible winning orders.
		switch {
		// Accept Oweidat taking the only herb.
		case replyA == success && replyB == missing:
			// Count this win for Oweidat.
			oweidatWins++
		// Accept Kanan winning. We can calculate his wins from the total at the end.
		case replyB == success && replyA == missing:
		// Reject any outcome other than exactly one winner.
		default:
			// Report both replies and the round in which they occurred.
			t.Fatalf("round %d: unexpected replies %q and %q", round, replyA, replyB)
		}
		// Start by treating A as the winner.
		winner, loser := a, b
		// Check whether B actually picked up the herb.
		if replyB == success {
			// Swap the labels to match the replies.
			winner, loser = b, a
		}
		// Check the number and identity of the winner's items.
		if len(winner.Inventory) != 1 || winner.Inventory[0] != world.w.Items["herb"] ||
			// Check that the other bag and the forest are both empty.
			len(loser.Inventory) != 0 || len(world.w.World.Locations["dark_forest"].Items) != 0 {
			// Report the round if the only herb vanished or was copied.
			t.Fatalf("round %d: item missing or duplicated", round)
		}
	}
	// Show how often each player won without requiring a particular order.
	t.Logf("%d rounds, one winner each time. Oweidat %d, Kanan %d.", rounds, oweidatWins, rounds-oweidatWins)
}
