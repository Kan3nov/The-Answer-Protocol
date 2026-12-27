// Implement the game actions selected by execCommand
package server

// Load the packages used by this file
import (
	// Convert between Go values and JSON bytes
	"encoding/json"
	// Format text and write it to a terminal or connection
	"fmt"
	// Read the keys of a map
	"maps"
	// Find and remove entries in slices
	"slices"
	// Trim, split or join text
	"strings"
	// "bufio"
	// Use the world types and the YAML loader
	worldcreater "github.com/qa3boos/tap/server/worldcreater"
)

// Look up a reply by the short error name used in the handlers
var Errors = map[string]string{
	// The first word is unknown
	"INVALID_CMD": "ERR 101 INVALID_CMD",
	// A command has missing or extra arguments
	"INVALID_ARGS": "ERR 102 INVALID_ARGS",
	// A player already uses that name
	"NAME_IN_USE": "ERR 201 NAME_IN_USE",
	// This connection already has a name
	"ALREADY_CONNECTED": "ERR 202 ALREADY_CONNECTED",
	// The player needs to run CONNECT first
	"USER_NOT_CONNECTED": "ERR 203 USER_NOT_CONNECTED",
	// The room has no exit that way
	"NO_EXIT": "ERR 301 NO_EXIT",
	// The direction is outside the four supported choices
	"INVALID_DIR": "ERR 302 INVALID_DIR",
	// The player needs to be in a group
	"NOT_IN_GROUP": "ERR 401 NOT_IN_GROUP",
	// The player already has a group
	"ALREADY_IN_GROUP": "ERR 402 ALREADY_IN_GROUP",
	// The group action is unknown
	"INVALID_GROUP_CMD": "ERR 403 INVALID_GROUP_CMD",
	// Return this when a player tries to take an unavailable item.
	"ITEM_NOT_FOUND": "ERR 404 ITEM_NOT_FOUND",
	// Return this when a player tries to drop an item they do not own.
	"ITEM_NOT_IN_INVENTORY": "ERR 404 ITEM_NOT_IN_INVENTORY",
	// This room has no matching character
	"NPC_NOT_FOUND": "ERR 404 NPC_NOT_FOUND",
	// This character is not an enemy
	"NPC_NOT_HOSTILE": "ERR 405 NPC_NOT_HOSTILE",
	// This character has no available quest
	"NO_QUEST_AVAILABLE": "ERR 406 NO_QUEST_AVAILABLE",
	// A group already uses this name
	"GROUP_NAME_IN_USE": "ERR 407 GROUP_NAME_IN_USE",
	// No group has the requested name
	"GROUP_NOT_FOUND": "ERR 408 GROUP_NOT_FOUND",
	// The player needs an invitation to this group
	"NOT_INVITED": "ERR 411 NOT_INVITED",
	// No registered player has the requested name
	"PLAYER_NOT_FOUND": "ERR 412 PLAYER_NOT_FOUND",
	// The chat audience is unknown
	"INVALID_CHAT_SCOPE": "ERR 501 INVALID_CHAT_SCOPE",
	// The connection failed
	"CONNECTION_FAILED": "ERR 900 CONNECTION_FAILED",
	// A message could not be sent
	"SEND_FAILED": "ERR 901 SEND_FAILED",
	// The player already has an active quest
	"ACTIVE_QUEST": "ERR 902 PLAYER HAS ACTIVE QUEST",
}

// Register a name on the player created for this connection
func connect(p *worldcreater.Player, words []string, world *World) string {
	// Check and register names under the same lock as the player map.
	world.mutex.Lock()
	// Release the lock when the function returns, even on errors.
	defer world.mutex.Unlock()

	// Expect CONNECT followed by one name
	if len(words) != 2 {
		// Tell the caller the arguments are invalid
		return Errors["INVALID_ARGS"]
		// Check whether someone else already uses the requested name.
	} else if _, exists := world.w.Players[words[1]]; exists {
		// Reject a duplicate name
		return Errors["NAME_IN_USE"]
		// Check whether this connection already has a player name
	} else if p.Name != "" {
		// Reject a second registration on the same connection
		return Errors["ALREADY_CONNECTED"]
	}
	// Save the requested name
	p.Name = words[1]
	// Mark this player as registered
	p.Is_connected = true
	// Get a copy of the starting room
	location := world.w.World.Locations["start"]
	// Add this name to the room's list
	location.Players = append(location.Players, p.Name)
	// Save the updated room value back in the map
	world.w.World.Locations["start"] = location
	// Make this same player reachable by name
	world.w.Players[p.Name] = p
	// Remember the room ID on the player
	p.Location = "start"
	// Copy the starting attack stat from the player defaults
	p.BaseAttack = world.w.Pschema.BaseAttack
	// Copy the special attack value from the starting stats.
	p.SpecialAttack = world.w.Pschema.SpecialAttack
	// Copy the initial health from the configuration
	p.Hp = world.w.Pschema.Hp
	// Copy the starting luck value
	p.Luck = world.w.Pschema.Luck

	// Tell handleConnection that registration worked
	return "OK connected"
}

// Remove a player after QUIT or a connection failure
func quit(p *worldcreater.Player, words []string, world *World) string {
	// Reject extra words after QUIT
	if len(words) != 1 {
		// Tell the caller the arguments are invalid
		return Errors["INVALID_ARGS"]
	}

	// Lock while changing the room and the player map together
	world.mutex.Lock()
	// Release the lock when the function returns, even on errors.
	defer world.mutex.Unlock()

	// Ignore a repeated QUIT or a late disconnect from an older session with this name.
	if !p.Is_connected || world.w.Players[p.Name] != p {
		// Send the goodbye reply for this connection.
		return "OK bye"
	}

	// Fetch the room the player is leaving
	location := world.w.World.Locations[p.Location]
	// Pass the address of this room so the helper can change its item list.
	dropAllItems(p, &location)
	// Remove the departing player from the room's list of names.
	location.Players = slices.DeleteFunc(location.Players, func(name string) bool {
		// Delete only entries that match this player's name.
		return name == p.Name
	})
	// Save both changes in the map, the dropped items and the updated player list.
	world.w.World.Locations[p.Location] = location

	// Remove the player from their group while we still hold the world lock.
	leaveGroupLocked(p, world)
	// Mark the session as disconnected so cleanup cannot run twice.
	p.Is_connected = false
	// Remove the entry counted by WHO
	delete(world.w.Players, p.Name)
	// Return the goodbye text that ends the session
	return "OK bye"
}

// The caller already holds world.mutex. Do not take the same lock twice during QUIT.
func leaveGroupLocked(p *worldcreater.Player, world *World) {
	// Look up the group using the name stored on the player.
	group := world.w.Groups[p.Group]
	// Check whether this player has a group in the world.
	if group == nil {
		// There is no group membership to remove.
		return
	}
	// Filter the departing member out of the group's player list.
	group.Players = slices.DeleteFunc(group.Players, func(name string) bool {
		// Return true for the name that should be removed.
		return name == p.Name
	})
	// Check whether that was the last member.
	if len(group.Players) == 0 {
		// Remove the empty group so its name is available again.
		delete(world.w.Groups, group.Name)
	}
	// Clear the group name on the player too.
	p.Group = ""
}

// Count registered players across all rooms
func who(words []string, world *World) string {
	// Check that WHO has no extra arguments
	if len(words) != 1 {
		// Tell the caller the arguments are invalid
		return Errors["INVALID_ARGS"]
	}
	// Protect the player map during the count
	world.mutex.Lock()
	// Count names in the map, including players in other rooms
	nPlayers := len(world.w.Players)
	// Let other handlers change the map again
	world.mutex.Unlock()
	// Build a reply like OK players=2
	return fmt.Sprintf("OK players=%d", nPlayers)
}

// Describe the current room to the player who sent LOOK
func look(p *worldcreater.Player, words []string, world *World) string {
	// Lock while reading the room
	world.mutex.Lock()
	// Release the lock whenever this function returns
	defer world.mutex.Unlock()
	// Check whether CONNECT has succeeded
	if !p.Is_connected {
		// Ask the player to connect first
		return Errors["USER_NOT_CONNECTED"]
		// Reject extra words after LOOK
	} else if len(words) != 1 {
		// This key is absent from Errors. An extra word after LOOK currently returns empty text.
		return Errors["102"]
	}
	// Find the room using the player's saved location
	location := world.w.World.Locations[p.Location]
	// Convert the room struct to readable JSON. The code ignores the error
	loc_info, _ := json.MarshalIndent(location, "", "    ")
	// Attach the JSON to the success reply
	return "OK " + string(loc_info)
}

// Move one player and keep both room lists in sync
func move(p *worldcreater.Player, words []string, world *World) string {
	// Protect the checks and both room updates with one lock
	world.mutex.Lock()
	// Release the lock whenever this function returns
	defer world.mutex.Unlock()
	// List the four accepted directions
	directions := []string{"north", "south", "east", "west"}
	// Fetch the room where the player is now
	old_room := world.w.World.Locations[p.Location]
	// Keep the old room ID so we can save it later
	old_room_title := p.Location
	// Check whether CONNECT has succeeded
	if !p.Is_connected {
		// Ask the player to connect first
		return Errors["USER_NOT_CONNECTED"]
		// Expect MOVE followed by one direction
	} else if len(words) != 2 {
		// Tell the caller the arguments are invalid
		return Errors["INVALID_ARGS"]
		// Lowercase the direction and check the list above
	} else if dir := strings.ToLower(words[1]); !slices.Contains(directions, dir) {
		// Reject a word like upwards
		return Errors["INVALID_DIR"]
		// Check whether this particular room has that exit
	} else if _, ok := old_room.Exits[dir]; !ok {
		// Report that the direction exists but the path is blocked here
		return Errors["NO_EXIT"]
		// Continue only after all movement checks pass
	} else {
		// Look up the destination room ID for this direction
		new_room_title := old_room.Exits[strings.ToLower(dir)]
		// Read the destination room from the map
		new_room := world.w.World.Locations[new_room_title]
		// Remove names from the old room when the test below returns true
		old_room.Players = slices.DeleteFunc(old_room.Players, func(name string) bool {
			// Match only this player's name
			return name == p.Name
		})
		// Add the player to the destination
		new_room.Players = append(new_room.Players, p.Name)
		// Store the updated destination room
		world.w.World.Locations[new_room_title] = new_room
		// Store the updated room the player left
		world.w.World.Locations[old_room_title] = old_room
		// Make future commands use the new room
		p.Location = new_room_title
		// Return the new room ID, for example OK room=dark_forest
		return "OK room=" + new_room_title
	}
}

// Choose which group action to perform
func groupManage(p *worldcreater.Player, words []string, world *World) string {
	// An empty name means the player has not registered
	if p.Name == "" {
		// Ask the player to connect first
		return Errors["USER_NOT_CONNECTED"]
	}
	// Select a group action. This line expects words[1] to contain the subcommand.
	switch strings.ToUpper(words[1]) {
	// A player wants a new group
	case "CREATE":
		// Create it and return the result
		return groupCreate(p, words, world)
	// A player wants to accept an invitation
	case "JOIN":
		// Check the invitation and add this player
		return groupJoin(p, words, world)
	// A player wants to exit the group
	case "LEAVE":
		// Remove the member and check for an empty group
		return groupLeave(p, words, world)
	// A member wants to invite another player
	case "INVITE":
		// Save the invitation on the target player
		return groupInvite(p, words, world)
	// The player requested details
	case "INFO":
		// Return information about this player's group
		return groupInfo(p, words, world)
	// Handle any other subcommand
	default:
		// Report that the subcommand is unknown
		return Errors["INVALID_GROUP_CMD"]
	}
}

// Create a group with this player as its first member
func groupCreate(p *worldcreater.Player, words []string, world *World) string {
	// Take the shared world lock before accessing game data
	world.mutex.Lock()
	// Release the lock whenever this function returns
	defer world.mutex.Unlock()
	// This version expects GROUP CREATE and a group name
	if len(words) != 3 {
		// Tell the caller the arguments are invalid
		return Errors["INVALID_ARGS"]
		// Check whether the player already belongs to a group
	} else if p.Group != "" {
		// Reject membership in a second group
		return Errors["ALREADY_IN_GROUP"]
		// Read the requested name and check if another group uses it
	} else if groupName := words[2]; slices.Contains(slices.Collect(maps.Keys(world.w.Groups)), groupName) {
		// Reject a duplicate group name
		return Errors["GROUP_NAME_IN_USE"]
		// Create the group after all checks pass
	} else {
		// Start the member list with the creator's name
		group := worldcreater.Group{Name: groupName, Players: []string{p.Name}}
		// Record the group on this player
		p.Group = groupName
		// Save a pointer so other players can find the group
		world.w.Groups[groupName] = &group
		// Tell the caller which group the player now belongs to
		return fmt.Sprintf("OK group=%s", groupName)
	}
}

// Join a group by name after receiving an invitation
func groupJoin(p *worldcreater.Player, words []string, world *World) string {
	// Take the shared world lock before accessing game data
	world.mutex.Lock()
	// Release the lock whenever this function returns
	defer world.mutex.Unlock()
	// Expect a group name after GROUP JOIN
	if len(words) != 3 {
		// Tell the caller the arguments are invalid
		return Errors["INVALID_ARGS"]
		// Check for an existing membership
	} else if p.Group != "" {
		// Reject membership in a second group
		return Errors["ALREADY_IN_GROUP"]
		// Look for the requested name among the group keys
	} else if groupName := words[2]; !slices.Contains(slices.Collect(maps.Keys(world.w.Groups)), groupName) {
		// Reject a name that does not exist
		return Errors["GROUP_NOT_FOUND"]
		// Check the invitations stored on this player
	} else if !slices.Contains(p.GroupInvites, groupName) {
		// Stop if the requested group never invited this player
		return Errors["NOT_INVITED"]
		// The group exists and the player has an invitation
	} else {
		// Get the pointer to that shared group
		group := world.w.Groups[groupName]
		// Add this player to its member list
		group.Players = append(group.Players, p.Name)
		// Record the membership on the player too
		p.Group = groupName
		// Tell the caller which group the player now belongs to
		return fmt.Sprintf("OK group=%s", groupName)
	}
}

// Invite another registered player into this group
func groupInvite(p *worldcreater.Player, words []string, world *World) string {
	// Take the shared world lock before accessing game data
	world.mutex.Lock()
	// Release the lock whenever this function returns
	defer world.mutex.Unlock()
	// Expect a name after GROUP INVITE
	if len(words) != 3 {
		// Tell the caller the arguments are invalid
		return Errors["INVALID_ARGS"]
		// Verify that the sender belongs to a group
	} else if p.Group == "" {
		// Report that the player has no group
		return Errors["NOT_IN_GROUP"]
		// Look for the requested player name in the world
	} else if playerName := words[2]; !slices.Contains(slices.Collect(maps.Keys(world.w.Players)), playerName) {
		// Report that this player is missing
		return Errors["PLAYER_NOT_FOUND"]
		// The named player exists
	} else {
		// Find the target player's record
		player := world.w.Players[playerName]
		// Add the group name to the target's invitation list
		player.GroupInvites = append(player.GroupInvites, p.Group)
		// Acknowledge the invitation to the sender. No event is sent here
		return "OK"
	}
}

// Remove a player from the current group
func groupLeave(p *worldcreater.Player, words []string, world *World) string {
	// Take the shared world lock before accessing game data
	world.mutex.Lock()
	// Release the lock whenever this function returns
	defer world.mutex.Unlock()
	// Expect only GROUP LEAVE
	if len(words) != 2 {
		// Tell the caller the arguments are invalid
		return Errors["INVALID_ARGS"]
		// Check whether this player has a group to leave
	} else if p.Group == "" {
		// Report that the player has no group
		return Errors["NOT_IN_GROUP"]
		// Remove the player from the group below
	} else {
		// Find the group using the name saved on this player
		group := world.w.Groups[p.Group]
		// Filter the member list using the function below
		group.Players = slices.DeleteFunc(group.Players, func(name string) bool {
			// Remove only this player's name
			return name == p.Name
		})
		// Check if the last member just left
		if len(group.Players) == 0 {
			// Remove the empty group from the world
			delete(world.w.Groups, group.Name)
		}
		// Clear the group name on the player
		p.Group = ""
		// Confirm that the player left
		return "OK"
	}
}

// Read the membership details for this player's group
func groupInfo(p *worldcreater.Player, words []string, world *World) string {
	// Take the shared world lock before accessing game data
	world.mutex.Lock()
	// Release the lock whenever this function returns
	defer world.mutex.Unlock()
	// Expect only GROUP INFO
	if len(words) != 2 {
		// Tell the caller the arguments are invalid
		return Errors["INVALID_ARGS"]
		// Check whether this player has a group
	} else if p.Group == "" {
		// Report that the player has no group
		return Errors["NOT_IN_GROUP"]
		// Retrieve the details of the current group
	} else {
		// Find the group using the name saved on this player
		group := world.w.Groups[p.Group]
		// Encode the value that the group pointer refers to
		info, _ := json.MarshalIndent(*group, "", "    ")
		// Return the JSON text directly
		return string(info)
	}
}

// Decide who should get this chat message
func chatManage(p *worldcreater.Player, words []string, world *World) string {
	// An empty name means the player has not registered
	if p.Name == "" {
		// Ask the player to connect first
		return Errors["USER_NOT_CONNECTED"]
		// Require a scope and at least one word of text
	} else if len(words) < 3 {
		// Tell the caller the arguments are invalid
		return Errors["INVALID_ARGS"]
	}
	// Match the audience without caring about letter case
	switch strings.ToUpper(words[1]) {
	// Everyone else on the server
	case "GLOBAL":
		// Send the message to the global audience
		return chatGlobal(p, words, world)
	// Other players in the same room
	case "ROOM":
		// Hand the text to the room chat function
		return chatRoom(p, words, world)
	// Other members of the player's group
	case "GROUP":
		// Hand the text to the group chat function
		return chatGroup(p, words, world)
	// Handle an unknown audience
	default:
		// Return the chat scope error to the sender
		return Errors["INVALID_CHAT_SCOPE"]
	}
}

// Send a global message to the other registered players
func chatGlobal(p *worldcreater.Player, words []string, world *World) string {
	// Take the shared world lock before accessing game data
	world.mutex.Lock()
	// Release the lock whenever this function returns
	defer world.mutex.Unlock()
	// Get the map of registered players
	players := world.w.Players
	// Print the player names in the server terminal for debugging.
	fmt.Println(slices.Collect(maps.Keys(players)))
	// Check each possible recipient
	for _, player := range players {
		// Skip the sender
		if p.Name != player.Name {
			// Join the message words and label them with the sender's name
			message := fmt.Sprintf("[GLOBAL] %s: %s", p.Name, strings.Join(words[2:], " "))
			// Send an event to this recipient in a separate goroutine
			go sendMsg(player.Con, "event", message)
		}
	}
	// Return OK to the sender while event sends can still be running
	return "OK"
}

// Send a message to members of the same group
func chatGroup(p *worldcreater.Player, words []string, world *World) string {
	// Take the shared world lock before accessing game data
	world.mutex.Lock()
	// Release the lock whenever this function returns
	defer world.mutex.Unlock()
	// Check whether the sender belongs to a group
	if p.Group == "" {
		// Report that the player has no group
		return Errors["NOT_IN_GROUP"]
	}
	// Get the map of registered players
	players := world.w.Players
	// Find the group using the name saved on this player
	group := world.w.Groups[p.Group]
	// Check each possible recipient
	for _, player := range players {
		// Include only group members other than the sender
		if slices.Contains(group.Players, player.Name) && p.Name != player.Name {
			// Add the group and sender names to the message
			message := fmt.Sprintf("[GROUP=%s] %s: %s", p.Group, p.Name, strings.Join(words[2:], " "))
			// Send an event to this recipient in a separate goroutine
			go sendMsg(player.Con, "event", message)
		}
	}
	// Return OK to the sender while event sends can still be running
	return "OK"
}

// Use the sender's current room for room chat
func chatRoom(p *worldcreater.Player, words []string, world *World) string {
	// Take the shared world lock before accessing game data
	world.mutex.Lock()
	// Release the lock whenever this function returns
	defer world.mutex.Unlock()
	// Get the map of registered players
	players := world.w.Players
	// Get the room that contains the sender
	room := world.w.World.Locations[p.Location]
	// Check each possible recipient
	for _, player := range players {
		// This checks the sender's room membership. It does not check the recipient's room.
		if slices.Contains(room.Players, p.Name) && p.Name != player.Name {
			// Add the room name, sender and message text
			message := fmt.Sprintf("[ROOM=%s] %s: %s", room.Name, p.Name, strings.Join(words[2:], " "))
			// Send an event to this recipient in a separate goroutine
			go sendMsg(player.Con, "event", message)
		}
	}
	// Return OK to the sender while event sends can still be running
	return "OK"
}

// Build a status reply for the player on this connection
func showStatus(p *worldcreater.Player) string {
	// Define the fields that will be sent to the client
	data := struct {
		// Include the player's level
		Level int `json:"Level"`
		// Include current health
		HP int `json:"HP"`
		// Include normal attack strength
		BaseAttack int `json:"BaseAttack"`
		// Include special attack strength
		SpecialAttack int `json:"SpecialAttack"`
		// Include the luck stat
		Luck int `json:"Luck"`
		// Include a description of the current quest
		CurrentQuest string `json:"CurrentQuest"`
	}{
		// Copy the level
		Level: p.Level,
		// Read the player's current health
		HP: p.Hp,
		// Copy normal attack strength
		BaseAttack: p.BaseAttack,
		// Copy special attack strength
		SpecialAttack: p.SpecialAttack,
		// Copy luck
		Luck: p.Luck,
		// Run a small function now to decide which quest text to show
		CurrentQuest: func() string {
			// Check for a quest pointer before reading it
			if p.CurrentQuest != nil {
				// Use the description of the active quest
				return p.CurrentQuest.Description
			}
			// Use fallback text when the player has no quest
			return "No active quest"
			// Call the function now and use its result as the CurrentQuest text.
		}(),
	}
	// Encode the selected status fields as JSON
	result, _ := json.MarshalIndent(data, "", "    ")
	// Return the JSON after OK
	return "OK " + string(result)
}

// Look for an NPC in this player's room
func Talk(p *worldcreater.Player, words []string, world *World) string {
	// Keep a concurrent MOVE or TAKE from changing the map while we read it.
	world.mutex.Lock()
	// Release the lock when the function returns, even on errors.
	defer world.mutex.Unlock()
	// Read each room key and its value
	for locName, value := range world.w.World.Locations {
		// Only inspect the room where the player is standing
		if locName == p.Location {
			// Read each NPC key and the data stored under it
			for npc, npcValue := range value.Npcs {
				// Match the NPC key. TALK expects the target in words[1].
				if npc == words[1] {
					// Join the NPC's dialogue lines with commas
					return strings.Join(npcValue.Dialogue, ",")
				}
			}
			// Report that no matching NPC was found
			return Errors["NPC_NOT_FOUND"]
		}
	}
	// No room matched the player's location
	return Errors["NPC_NOT_FOUND"]
}

// Build a list from all world quests. No player is passed here
func questLists(world *World) string {
	// Wait for a concurrent quest update to finish before reading the shared list.
	world.mutex.Lock()
	// Release the lock when the function returns, even on errors.
	defer world.mutex.Unlock()
	// Define one row in the list returned to the client
	type QuestInfo struct {
		// Identify the quest
		QuestID string `json:"quest_id"`
		// Include its current state
		Status string `json:"status"`
		// Store the progress as text, such as 0/3
		Progress string `json:"progress"`
	}
	// Start with an empty result slice
	var filteredQuests []QuestInfo

	// Read each quest in the shared index
	for _, val := range world.w.Quests {
		// Keep only active and completed quests
		if val.Status == "active" || val.Status == "completed" {
			// Create one result row
			data := QuestInfo{
				// Copy the ID
				QuestID: val.QuestID,
				// Convert the named status type to a plain string
				Status: string(val.Status),
				// Format the current count and the target count
				Progress: fmt.Sprintf("%d/%d", val.Progress, val.Required),
			}
			// Add the row to the result list
			filteredQuests = append(filteredQuests, data)
		}
	}

	// Check whether the filter found any quests
	if len(filteredQuests) == 0 {
		// Return plain text for an empty list in this version
		return "No active or completed quests"
	}
	// Encode the nonempty list as JSON
	result, _ := json.MarshalIndent(filteredQuests, "", "    ")
	// Send the list back to the calling handler as text
	return "OK " + string(result)
}

// Find an available quest offered by the named character
func getQuest(p *worldcreater.Player, words []string, world *World) string {
	// Keep the lookup and status update together when two clients ask at once.
	world.mutex.Lock()
	// Release the lock when the function returns, even on errors.
	defer world.mutex.Unlock()
	// Define the fields of the reply for starting a quest
	type Quest struct {
		// Include the unique quest key
		QuestID string `json:"quest_id"`
		// Include the objective text
		Description string `json:"description"`
		// Include the item IDs offered as a reward
		Reward []string `json:"reward"`
		// Include the state captured when the reply is built
		Status string `json:"status"`
	}
	// Check if this player already has a quest
	if p.CurrentQuest != nil {
		// Reject a second quest for this player
		return Errors["ACTIVE_QUEST"]
	}
	if len(words) < 2 {
		return Errors["INVALID_ARGS"]
	}
	// Read each room key and its value
	for locName, locStruct := range world.w.World.Locations {
		// Only search in the player's current room
		if locName == p.Location {
			// Visit the characters in this room
			for npcName, npcStruct := range locStruct.Npcs {
				// Look up the quest giver named in the second word of QUEST.
				if npcName == words[1] {
					// Check the quests offered by this NPC
					for _, aviQuest := range npcStruct.Quests {
						// Only accept a quest marked available
						if aviQuest.Status == "available" {
							// Prepare the reply before changing the quest state
							data := Quest{
								// Copy the quest ID
								QuestID: aviQuest.QuestID,
								// Copy the objective
								Description: aviQuest.Description,
								// Copy the list of reward IDs
								Reward: aviQuest.Reward,
								// Save the current status, which is still available here
								Status: string(aviQuest.Status),
							}
							// Store the same quest pointer that the NPC and world index use
							p.CurrentQuest = aviQuest
							// Change the shared quest to active. This affects other players too
							aviQuest.Status = "active"
							// Encode the earlier reply, which still says available
							result, _ := json.MarshalIndent(data, "", "    ")
							// Return the quest information to the handler
							return "OK " + string(result)
						}
					}
					// The NPC exists but no quest was available
					return Errors["NO_QUEST_AVAILABLE"]
				}
			}
			// No NPC in this room matched the supplied key
			return Errors["NPC_NOT_FOUND"]
		}
	}
	// No room matched the player's saved location
	return "UNDEFIND ERROR"
}

// Show all items in the player's inventory
func inventory(p *worldcreater.Player, words []string, world *World) string {
	// Lock the shared world
	world.mutex.Lock()
	// Unlock when the function returns
	defer world.mutex.Unlock()

	// Check if the player is connected
	if !p.Is_connected {
		// Stop here and send error 203 if the player has not connected.
		return Errors["USER_NOT_CONNECTED"]
	}

	// Check if the command has extra arguments
	if len(words) > 1 {
		// Stop here and send error 102 for a command like INVENTORY herb.
		return Errors["INVALID_ARGS"]
	}

	// Start with an empty list so a player carrying nothing gets [] instead of null.
	itemIDs := []string{}
	// Loop through the pointers in the player's bag. We only need the item, so skip the index.
	for _, item := range p.Inventory {
		// Skip empty pointers just as DROP does.
		if item != nil {
			// Append the ID, for example "herb", instead of the display name "Healing Herb".
			itemIDs = append(itemIDs, item.ID)
		}
	}

	// Convert the list of IDs into JSON bytes. A slice of strings is safe to encode.
	// For one herb the bytes are [91 34 104 101 114 98 34 93], which spell ["herb"].
	data, _ := json.Marshal(itemIDs)
	// Convert the JSON bytes to text and add the success prefix once.
	// Example reply is OK ["herb","iron_sword"].
	return "OK " + string(data)
}

// Pick up one item from the player's current room.
func take(p *worldcreater.Player, words []string, world *World) string {
	// Lock the shared world before reading the room.
	world.mutex.Lock()
	// Unlock on every return, including errors.
	defer world.mutex.Unlock()

	// Check that the player is connected.
	if !p.Is_connected {
		// Ask the player to run CONNECT first.
		return Errors["USER_NOT_CONNECTED"]
	}

	// Expect TAKE and exactly one item ID.
	if len(words) != 2 {
		// Report missing or extra arguments.
		return Errors["INVALID_ARGS"]
	}

	// Read the requested ID, for example "herb".
	itemID := words[1]
	// Find the player's current room ID.
	roomID := p.Location
	// Get the room from the map.
	room := world.w.World.Locations[roomID]

	// Start with no matching position.
	itemIndex := -1
	// Search the IDs on the floor.
	for index, currentID := range room.Items {
		// Compare the current ID with the requested ID.
		if currentID == itemID {
			// Save the position for deletion.
			itemIndex = index
			// Stop at the first match.
			break
		}
	}

	// Reject the request if the item is not in this room.
	if itemIndex == -1 {
		// Report that the requested item is unavailable.
		return Errors["ITEM_NOT_FOUND"]
	}

	// Look up the item pointer in the global map.
	item, exists := world.w.Items[itemID]
	// Check the pointer before reading its fields.
	if !exists || item == nil {
		// Report that the requested item is unavailable.
		return Errors["ITEM_NOT_FOUND"]
	}

	// Check that the player may take this item.
	if !item.Obtainable {
		// Report that the requested item is unavailable.
		return Errors["ITEM_NOT_FOUND"]
	}

	// Add the pointer to the player's inventory.
	p.Inventory = append(p.Inventory, item)
	// Remove exactly one ID from the floor.
	room.Items = slices.Delete(room.Items, itemIndex, itemIndex+1)
	// Save the updated room in the map.
	world.w.World.Locations[roomID] = room

	// Return the ID of the item that was picked up.
	return "OK taken=" + itemID
}

// Drop one item from the player's inventory into the current room.
func drop(p *worldcreater.Player, words []string, world *World) string {
	// Lock the shared world.
	world.mutex.Lock()

	// Unlock on every return, including errors.
	defer world.mutex.Unlock()

	// Check if the player is connected.
	if !p.Is_connected {
		// Ask the player to run CONNECT first.
		return Errors["USER_NOT_CONNECTED"]
	}

	// Expect DROP and exactly one item ID.
	if len(words) != 2 {
		// Report missing or extra arguments.
		return Errors["INVALID_ARGS"]
	}

	// Get the requested item ID.
	itemID := words[1]

	// Get the player's current location ID.
	roomID := p.Location

	// Get the current room from the world.
	room := world.w.World.Locations[roomID]

	// Start with no matching position.
	itemIndex := -1

	// Search the player's inventory.
	for index, item := range p.Inventory {
		// Check the pointer before reading the item ID.
		if item != nil && item.ID == itemID {
			// Save the position of the first match.
			itemIndex = index

			// Stop searching.
			break
		}
	}

	// Return an error if the player does not have this item.
	if itemIndex == -1 {
		// Tell the player that the requested item is missing from the bag.
		return Errors["ITEM_NOT_IN_INVENTORY"]
	}

	// Add the item ID to the current room.
	room.Items = append(room.Items, itemID)

	// Remove the item pointer from the player's inventory.
	p.Inventory = slices.Delete(p.Inventory, itemIndex, itemIndex+1)

	// Save the updated room back into the map.
	world.w.World.Locations[roomID] = room

	// Return the ID of the dropped item.
	return "OK dropped=" + itemID
}

// Drop all items from the player's inventory into the current room.
// The caller holds world.mutex and saves the room after this function returns.
func dropAllItems(p *worldcreater.Player, room *worldcreater.Location) {
	// Loop through all items in the player's inventory.
	for _, item := range p.Inventory {
		// Check if the item pointer is valid.
		if item != nil {
			// Add the item ID to the current room.
			room.Items = append(room.Items, item.ID)
		}
	}

	// Clear the player's inventory.
	p.Inventory = nil
}

// func fight(p *worldcreater.Player, words []string, world *World) string {
// 	var npc *worldcreater.NPC
// 	for locName, locStruct := range world.w.World.Locations{
// 		if locName == p.Location{
// 			for npcName, npcStruct := range locStruct.Npcs{
// 				if npcName == words[1] {
// 					npc = npcStruct
// 				}
// 			}
// 		}
// 	}
// 	if npc == nil {
// 		return Errors["NPC_NOT_FOUND"]
// 	}
// 	npcSchema := struct{
// 		HP int
// 		Damage int
// 	}{
// 		HP: npc.Stats.HP,
// 		Damage: npc.Stats.Damage,
// 	}
// 	playerSchema := struct {
// 		HP int
// 		LUCK int
// 		BASEATTACK int
// 		SPEACIALATTAK int
// 	}{
// 		HP: p.Hp,
// 		LUCK: p.Luck,
// 		BASEATTACK: p.BaseAttack,
// 		SPEACIALATTAK: p.SpecialAttack,
// 	}

// 	msgReceiver := MsgReceiver{bufio.NewReader(p.Con), p.Con}
// 	for npcSchema.HP > 0 && playerSchema.HP > 0 {

// 		msg, err := ReceiveMsg(msgReceiver)
// 		if err != nil {
// 			// handel error
// 			// clean up
// 		}
// 		// receive a message and handel ping type message
// 		// use isFightCmd to check the command type
// 		// reject any other commands
// 		// implement each command
// 		// if flee:
// 			// return "loss"
// 		if npcSchema.HP == 0{
// 			return "win"
// 		}else if playerSchema.HP == 0 {
// 			return "loss"
// 		}else if  npcSchema.HP == 0 && playerSchema.HP == 0 {
// 			return "draw"
// 		}
// 	}

// 	return ""
// }
