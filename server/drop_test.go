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

// Failed commands must leave the bag and the room unchanged.
func TestDropErrors(t *testing.T) {
	// Load a fresh world so other tests cannot affect this one.
	world := newTakeWorld(t)
	// Create a player with an empty bag and no registered name.
	p := &wc.Player{}
	// Require a registered player before using DROP herb.
	checkGameReply(t, world, p, "DROP herb", "ERR 203 USER_NOT_CONNECTED")
	// Register Oweidat in the starting village.
	checkGameReply(t, world, p, "CONNECT Oweidat", "OK connected")
	// Move into the forest where the herb grows.
	checkGameReply(t, world, p, "MOVE north", "OK room=dark_forest")
	// Reject the wrong argument count in DROP.
	checkGameReply(t, world, p, "DROP", "ERR 102 INVALID_ARGS")
	// Reject the wrong argument count in DROP herb sword.
	checkGameReply(t, world, p, "DROP herb sword", "ERR 102 INVALID_ARGS")
	// Verify that the bag does not contain the requested item.
	checkGameReply(t, world, p, "DROP herb", "ERR 404 ITEM_NOT_IN_INVENTORY")
	// Check that the bag is empty.
	checkGameReply(t, world, p, "INVENTORY", "OK []")
	// Check that the forest still has its original herb.
	if !slices.Equal(world.w.World.Locations[p.Location].Items, []string{"herb"}) {
		// Stop if a rejected DROP changed the room.
		t.Fatal("a failed DROP changed the floor")
	}
}

// Take a herb, change rooms, and drop it between other items.
func TestDropInCurrentRoom(t *testing.T) {
	// Load a fresh world so other tests cannot affect this one.
	world := newTakeWorld(t)
	// Create a player with an empty bag and no registered name.
	p := &wc.Player{}
	// Register Oweidat in the starting village.
	checkGameReply(t, world, p, "CONNECT Oweidat", "OK connected")
	// Move into the forest where the herb grows.
	checkGameReply(t, world, p, "MOVE north", "OK room=dark_forest")
	// Pick up herb and check the success reply.
	checkGameReply(t, world, p, "TAKE herb", "OK taken=herb")
	// Move from the forest into the cave.
	checkGameReply(t, world, p, "MOVE east", "OK room=abandoned_cave")
	// Pick up iron_ore and check the success reply.
	checkGameReply(t, world, p, "TAKE iron_ore", "OK taken=iron_ore")
	// Pick up rare_crystal and check the success reply.
	checkGameReply(t, world, p, "TAKE rare_crystal", "OK taken=rare_crystal")
	// Check the list of IDs and their order in the bag.
	checkGameReply(t, world, p, "INVENTORY", `OK ["herb","iron_ore","rare_crystal"]`)
	// Removing the middle entry must preserve both neighbors.
	checkGameReply(t, world, p, "DROP iron_ore", "OK dropped=iron_ore")
	// Check the list of IDs and their order in the bag.
	checkGameReply(t, world, p, "INVENTORY", `OK ["herb","rare_crystal"]`)
	// Put herb on the floor and check the returned ID.
	checkGameReply(t, world, p, "  drop  herb ", "OK dropped=herb")
	// Verify that the bag does not contain the requested item.
	checkGameReply(t, world, p, "DROP herb", "ERR 404 ITEM_NOT_IN_INVENTORY")
	// Check the list of IDs and their order in the bag.
	checkGameReply(t, world, p, "INVENTORY", `OK ["rare_crystal"]`)
	// Check the cave for the original ore and the new herb.
	if !slices.Equal(world.w.World.Locations["abandoned_cave"].Items, []string{"iron_ore", "herb"}) ||
		// Also check that no herb appeared back in the forest.
		len(world.w.World.Locations["dark_forest"].Items) != 0 {
		// Report a misplaced or duplicated item.
		t.Fatal("wrong room or number of dropped items")
	}
}

// One command must move just one copy, even if an ID appears twice.
func TestDropOnlyOneCopy(t *testing.T) {
	// Load a fresh world so other tests cannot affect this one.
	world := newTakeWorld(t)
	// Get the shared definition of a herb.
	herb := world.w.Items["herb"]
	// Give one player two copies of the same item.
	p := &wc.Player{Location: "start", Is_connected: true, Inventory: []*wc.Item{herb, herb}}
	// Put herb on the floor and check the returned ID.
	checkGameReply(t, world, p, "DROP herb", "OK dropped=herb")
	// Check the list of IDs and their order in the bag.
	checkGameReply(t, world, p, "INVENTORY", `OK ["herb"]`)
	// Count the herbs on the floor after a single DROP.
	if !slices.Equal(world.w.World.Locations["start"].Items, []string{"herb"}) {
		// Fail if DROP moved more or fewer than one copy.
		t.Fatal("DROP must put exactly one copy on the floor")
	}
}

// A nil pointer is not an item. The loop should still find the next entry.
func TestDropSkipsNil(t *testing.T) {
	// Load a fresh world so other tests cannot affect this one.
	world := newTakeWorld(t)
	// Put a nil pointer before a valid herb to check that the search skips it.
	p := &wc.Player{Location: "start", Is_connected: true, Inventory: []*wc.Item{nil, world.w.Items["herb"]}}
	// Put herb on the floor and check the returned ID.
	checkGameReply(t, world, p, "DROP herb", "OK dropped=herb")
	// Check that the bag is empty.
	checkGameReply(t, world, p, "INVENTORY", "OK []")
}
