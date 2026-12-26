// Run these checks inside the server package so they can call the command handlers.
package server

// Load the packages used in this file.
import (
	// Use wc as a short name for the game types and the YAML loader.
	wc "github.com/qa3boos/tap/server/worldcreater"
	// Use Go's test helpers to check the results.
	"testing"
)

// Check INVENTORY replies and make sure looking in a bag never changes it.
func TestInventoryReview(t *testing.T) {
	// Load the same item definitions the server uses.
	cfg, err := wc.LoadConfig("config/config.yaml")
	// Check whether the operation failed.
	if err != nil {
		// Stop this test and print the error.
		t.Fatal(err)
	}
	// Wrap the loaded data in a world with its own lock.
	world := &World{w: cfg}
	// Run each row below as a separate INVENTORY example.
	for _, test := range []struct {
		// Store a short test name and the text the player sends.
		desc, cmd string
		// Decide whether this player already ran CONNECT.
		connected bool
		// List the item IDs to put in this player's bag.
		keys []string
		// Store the exact reply we expect.
		want string
	}{
		// Reject a player who has no session yet.
		{"before_connect", "INVENTORY", false, nil, "ERR 203 USER_NOT_CONNECTED"},
		// Reject INVENTORY with an extra word.
		{"extra_argument", "INVENTORY herb", true, nil, "ERR 102 INVALID_ARGS"},
		// Expect an empty JSON array for a new bag.
		{"empty", "INVENTORY", true, nil, "OK []"},
		// Check the quotes around one item ID.
		{"one", "INVENTORY", true, []string{"herb"}, `OK ["herb"]`},
		// Check that three IDs keep their original order.
		{"three", "INVENTORY", true, []string{"herb", "iron_sword", "health_potion"}, `OK ["herb","iron_sword","health_potion"]`},
	} {
		// Show the example's name in the test output.
		t.Run(test.desc, func(t *testing.T) {
			// Set the player's connection state for this example.
			p := &wc.Player{Is_connected: test.connected}
			// Visit each requested starting item.
			for _, key := range test.keys {
				// Find the item definition by its map key.
				it := cfg.Items[key]
				// Check that loading the YAML also filled the item's ID.
				if it == nil || it.ID != key {
					// Show which map key failed the check.
					t.Fatal("missing ID", key)
				}
				// Put the item pointer in the test bag.
				p.Inventory = append(p.Inventory, it)
			}
			// Run the command through the same parser the server uses.
			got, err := handleCmd(p, test.cmd, world)
			// Show the reply when tests run with -v.
			t.Log(got)
			// Compare both the error and the returned text.
			if err != nil || got != test.want {
				// Print the actual and expected replies to help find formatting mistakes.
				t.Fatalf("got %q want %q err %v", got, test.want, err)
			}
			// Check that INVENTORY kept the same number of items.
			if len(p.Inventory) != len(test.keys) {
				// Fail if reading the bag added or removed anything.
				t.Fatal("bag length changed")
			}
			// Check each original position in the bag.
			for i, key := range test.keys {
				// Compare the item pointer with the one we put there.
				if p.Inventory[i] != cfg.Items[key] {
					// Fail if reading the bag replaced or reordered an item.
					t.Fatal("item changed")
				}
			}
		})
	}
}
