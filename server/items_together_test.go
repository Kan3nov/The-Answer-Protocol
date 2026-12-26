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

// Use one start signal and the same World for two players. Return replies
// in player order even when the second request finishes first.
func playTogether(t *testing.T, world *World, a, b *wc.Player, cmdA, cmdB string) (string, string) {
	// Report test failures at the line that called this helper.
	t.Helper()
	// Create a signal that both requests can wait on.
	start := make(chan struct{})
	// Give each player a separate channel for their reply.
	replyA, replyB := make(chan string), make(chan string)
	// Prepare a worker that runs one command for one player.
	run := func(p *wc.Player, cmd string, reply chan string) {
		// Wait for the test to release both players.
		<-start
		// Run the command through the normal server parser.
		body, err := handleCmd(p, cmd, world)
		// Check whether the operation failed.
		if err != nil {
			// Record the error and still deliver the reply so the test can finish.
			t.Errorf("%s: %v", cmd, err)
		}
		// Send the reply back to the waiting test.
		reply <- body
	}
	// Start A's worker and let it wait at the start signal.
	go run(a, cmdA, replyA)
	// Start B's worker on the same world.
	go run(b, cmdB, replyB)
	// Release both goroutines with one signal.
	close(start)
	// Wait for both results and keep them in player order.
	return <-replyA, <-replyB
}

// Register both players and move them into the same forest.
func enterForest(t *testing.T, world *World) (*wc.Player, *wc.Player) {
	// Report test failures at the line that called this helper.
	t.Helper()
	// Create two independent players with empty bags.
	a, b := &wc.Player{}, &wc.Player{}
	// Ask both players to enter the server together.
	x, y := playTogether(t, world, a, b, "CONNECT Oweidat", "CONNECT Kanan")
	// Check that both names were registered.
	if x != "OK connected" || y != "OK connected" {
		// Show both CONNECT replies if either one failed.
		t.Fatalf("CONNECT: %q / %q", x, y)
	}
	// Move both players north at the same time.
	x, y = playTogether(t, world, a, b, "MOVE north", "MOVE north")
	// Check that both players ended up in the dark forest.
	if x != "OK room=dark_forest" || x != y {
		// Print the two MOVE replies to diagnose a location error.
		t.Fatalf("MOVE: %q / %q", x, y)
	}
	// Give the caller both players in the same room.
	return a, b
}

// Read both inventories through the actual command handler. Inspect the
// floor after both commands have returned, when no writer is running.
func checkHerb(t *testing.T, world *World, a, b *wc.Player, wantA, wantB string, floor ...string) {
	// Report test failures at the line that called this helper.
	t.Helper()
	// Read both bags through INVENTORY.
	x, y := playTogether(t, world, a, b, "INVENTORY", "INVENTORY")
	// Read the floor after both commands have finished.
	items := world.w.World.Locations["dark_forest"].Items
	// Check the two bags and the floor in the same test.
	if x != wantA || y != wantB || !slices.Equal(items, floor) {
		// Show all three actual and expected values.
		t.Fatalf("inventories %q, %q, floor %v. Want %q, %q, %v", x, y, items, wantA, wantB, floor)
	}
}

// Pass the same herb back and forth without resetting either bag or room.
func TestItemsTogether(t *testing.T) {
	// Load a fresh world so other tests cannot affect this one.
	world := newTakeWorld(t)
	// Put both players in the room that starts with a herb.
	owner, other := enterForest(t, world)
	// Define the reply for an empty bag.
	const empty = "OK []"
	// Define the reply for the player holding the herb.
	const holding = `OK ["herb"]`
	// Run enough rounds to see different command orders.
	const rounds = 1000
	// Check the initial state with one herb on the ground.
	checkHerb(t, world, owner, other, empty, empty, "herb")
	// Pick up herb and check the success reply.
	checkGameReply(t, world, owner, "TAKE herb", "OK taken=herb")
	// Check that the herb moved from the floor into the first bag.
	checkHerb(t, world, owner, other, holding, empty)

	// The second player cannot drop an item from the first player's bag.
	x, y := playTogether(t, world, owner, other, "INVENTORY", "DROP herb")
	// Check that a player with an empty bag cannot drop the other player's herb.
	if x != holding || y != "ERR 404 ITEM_NOT_IN_INVENTORY" {
		// Print both replies if the ownership check fails.
		t.Fatalf("wrong owner: %q, %q", x, y)
	}

	// Count the transfers that succeed without a retry.
	immediate := 0
	// Repeat with the players taking turns as the owner.
	for round := 1; round <= rounds; round++ {
		// Have the owner drop the herb while the other player tries to pick it up.
		dropped, taken := playTogether(t, world, owner, other, "DROP herb", "TAKE herb")
		// Check that the owner's DROP always succeeds.
		if dropped != "OK dropped=herb" {
			// Show the round number and the failed DROP.
			t.Fatalf("round %d: %q", round, dropped)
		}
		// Check which command got the lock first.
		switch taken {
		// Handle a TAKE that found the newly dropped herb.
		case "OK taken=herb":
			// The server processed DROP first.
			immediate++
		// Handle a TAKE that ran while the herb was still in the first bag.
		case "ERR 404 ITEM_NOT_FOUND":
			// TAKE ran first. The herb must be on the floor after DROP.
			checkHerb(t, world, owner, other, empty, empty, "herb")
			// Pick up herb and check the success reply.
			checkGameReply(t, world, other, "TAKE herb", "OK taken=herb")
		// Reject replies other than success or item not found.
		default:
			// Show the round and the unexpected reply.
			t.Fatalf("round %d: %q", round, taken)
		}

		// There is one herb, in the other player's bag, and none on the floor.
		checkHerb(t, world, owner, other, empty, holding)
		// Let the new owner drop the herb in the next round.
		owner, other = other, owner
	}
	// Print the number of first attempts and retries.
	t.Logf("%d transfers. DROP first: %d. TAKE first, then retry: %d.", rounds, immediate, rounds-immediate)
}

// Different items dropped in the same room must both survive the update.
func TestDropTogether(t *testing.T) {
	// Load a fresh world so other tests cannot affect this one.
	world := newTakeWorld(t)
	// Start two players in the forest for an item swap.
	a, b := enterForest(t, world)
	// Pick up herb and check the success reply.
	checkGameReply(t, world, a, "TAKE herb", "OK taken=herb")
	// Move from the forest into the cave.
	checkGameReply(t, world, a, "MOVE east", "OK room=abandoned_cave")
	// Move from the forest into the cave.
	checkGameReply(t, world, b, "MOVE east", "OK room=abandoned_cave")
	// Pick up rare_crystal and check the success reply.
	checkGameReply(t, world, b, "TAKE rare_crystal", "OK taken=rare_crystal")
	// Have each player drop a different item in the same room.
	x, y := playTogether(t, world, a, b, "DROP herb", "DROP rare_crystal")
	// Check that both items reached the floor.
	if x != "OK dropped=herb" || y != "OK dropped=rare_crystal" {
		// Show both DROP replies on failure.
		t.Fatalf("DROP: %q, %q", x, y)
	}
	// Sort a copy so either execution order is valid.
	floor := slices.Clone(world.w.World.Locations["abandoned_cave"].Items)
	// Sort the IDs so either order of the two drops passes.
	slices.Sort(floor)
	// Check that the two dropped items and the original ore are present.
	if !slices.Equal(floor, []string{"herb", "iron_ore", "rare_crystal"}) {
		// Show which items ended up in the cave.
		t.Fatalf("wrong floor after DROP: %v", floor)
	}
	// Have each player take the item the other one dropped.
	x, y = playTogether(t, world, a, b, "TAKE rare_crystal", "TAKE herb")
	// Check that each TAKE returned the requested ID.
	if x != "OK taken=rare_crystal" || y != "OK taken=herb" {
		// Print both replies if the swap failed.
		t.Fatalf("TAKE: %q, %q", x, y)
	}
	// Inspect both bags after the exchange.
	x, y = playTogether(t, world, a, b, "INVENTORY", "INVENTORY")
	// Check that the players swapped items and left the ore behind.
	if x != `OK ["rare_crystal"]` || y != `OK ["herb"]` || !slices.Equal(world.w.World.Locations[a.Location].Items, []string{"iron_ore"}) {
		// Show what each player ended up holding.
		t.Fatalf("unexpected swap: %q, %q", x, y)
	}
}

// Two connections cannot register the same player name.
func TestSimultaneousNames(t *testing.T) {
	// Load a fresh world so other tests cannot affect this one.
	world := newTakeWorld(t)
	// Create two independent players with empty bags.
	a, b := &wc.Player{}, &wc.Player{}
	// Request the same name from both sessions at once.
	x, y := playTogether(t, world, a, b, "CONNECT Same", "CONNECT Same")
	// Check whether player A was the one rejected.
	if x == "ERR 201 NAME_IN_USE" {
		// Put the successful reply first so either player can win.
		x, y = y, x
	}
	// Require one success, one rejection and one registered player.
	if x != "OK connected" || y != "ERR 201 NAME_IN_USE" || len(world.w.Players) != 1 ||
		// Check that the name also appears only once in the village.
		!slices.Equal(world.w.World.Locations["start"].Players, []string{"Same"}) {
		// Show the replies if the duplicate name check failed.
		t.Fatalf("duplicate name: %q, %q", x, y)
	}
}
