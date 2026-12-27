// Define the game data and load it from YAML
package worldcreater

// Load the packages used by this file
import (
	// Format text and write it to a terminal or connection
	"fmt"
	// Use TCP connections and network addresses
	"net"
	// Access files and process functions
	"os"

	// Decode the YAML file into Go structs
	"go.yaml.in/yaml/v4"
)

// Give item effects their own text type
type EffectType string

// Name the effect values the game data can describe
const (
	// Identify a damage effect
	EffectDamage EffectType = "damage"
	// Identify an attack bonus
	EffectAttackBoost EffectType = "attack_boost"
	// Identify an effect that restores health
	EffectHeal EffectType = "heal"
	// Identify a full defense effect
	EffectFullDefense EffectType = "full_defense"
	// Identify a stamina bonus
	EffectStaminaBoost EffectType = "stamina_boost"
)

// Use this type for the current state of a quest
type QuestStatus string

// Use this type for the task a quest requires
type QuestType string

// Define the three quest states
const (
	// The player has finished the objective
	QuestCompleted QuestStatus = "completed"
	// The quest has started
	QuestActive QuestStatus = "active"
	// The quest can be picked up
	QuestAvailable QuestStatus = "available"
)

// Define the supported objective categories
const (
	// Count defeated enemies
	Defeat QuestType = "defeat"
	// Count collected items
	Collect QuestType = "collect"
)

// Describe the role of a non-player character
type NpcType string

// Match the role names in the world data
const (
	// This character offers quests
	QustGiver NpcType = "quest_giver"
	// This character can be an opponent
	Enemy NpcType = "enemy"
	// This character offers dialogue
	Dialogue NpcType = "dialogue"
)

// Describe one effect an item can have
type Effect struct {
	// Choose the kind of effect
	Type EffectType
	// Store the strength of the effect
	Value float64
	// Record how long the effect lasts
	Duration int
}

// Store the state of one player on the server
type Player struct {
	// Send private messages through this player's connection
	Con net.Conn
	// Save the name chosen by CONNECT
	Name string
	// Store the player's level
	Level int
	// Keep the room key, for example dark_forest
	Location string
	// Track whether registration succeeded
	Is_connected bool
	// Store the current group name or an empty string
	Group string
	// List group names that invited this player
	GroupInvites []string
	// Keep the player's current health
	Hp int
	// Record the normal attack value
	BaseAttack int
	// Record the special attack value
	SpecialAttack int
	// Keep the player's luck stat
	Luck int
	// Point to the current quest. A nil pointer means none is active
	CurrentQuest *Quest
	// Store pointers to held items. INVENTORY reads this slice
	Inventory []*Item
}

// Read the starting stats that CONNECT copies into each player
type PlayerSchema struct {
	// Load the initial health from the YAML hp key
	Hp int `yaml:"hp"`
	// Load the starting attack value
	BaseAttack int `yaml:"baseAttack"`
	// Load the starting special attack value
	SpecialAttack int `yaml:"specialAttack"`
	// Load the starting luck value
	Luck int `yaml:"luck"`
}

// Store one group in the game world
type Group struct {
	// Use the group name as a key in the group map
	Name string
	// Keep the names of its members
	Players []string
}

// Combine the YAML data with the maps created while the server runs
type Config struct {
	// Load rooms and their exits
	World WorldConfig `yaml:"world"`
	// Read the default stats for new players
	Pschema PlayerSchema `yaml:"pschema"`
	// Find an item by ID. The key herb points to the item named Healing Herb
	Items map[string]*Item `yaml:"items"`

	// Look up connected players by name. The dash skips this map during YAML loading
	Players map[string]*Player `yaml:"-"`
	// Store groups created during this server session
	Groups map[string]*Group `yaml:"-"`
	// Find a quest by ID. These pointers also appear in the NPC data
	Quests map[string]*Quest `yaml:"-"`
}

// Describe a quest and its current progress
type Quest struct {
	// Identify this quest across the world
	QuestID string `yaml:"quest_id"`
	// Track whether the quest is available, active or completed
	Status QuestStatus `yaml:"status"`
	// Choose a defeat or collect objective
	Qtype QuestType `yaml:"qtype"`
	// Explain the objective to the player
	Description string `yaml:"description"`
	// Store the target ID, such as forest_wolf
	Target string `yaml:"target"`
	// Set how many targets are needed
	Required int `yaml:"required"`
	// List the reward item IDs
	Reward []string `yaml:"reward"`
	// Keep the current count in memory. This field is skipped when reading YAML
	Progress int `yaml:"-"`
}

// Group the rooms loaded from the world section
type WorldConfig struct {
	// Map each room ID to a Location value. Save the value back after edits
	Locations map[string]Location `yaml:"locations"`
}

// Describe one room and what is inside it
type Location struct {
	// Show this name to players
	Name string `yaml:"name"`
	// Describe the surroundings
	Description string `yaml:"description"`
	// Map a direction such as north to the destination room ID
	Exits map[string]string `yaml:"exits"`
	// Look up a character by its key in this room
	Npcs map[string]*NPC `yaml:"npcs"`
	// Store the item IDs that TAKE and DROP move to and from the floor.
	Items []string `yaml:"items"`
	// Track the names of players currently in the room
	Players []string
}

// Describe an item shared by the catalog and any players holding it.
type Item struct {
	// Keep the map key here. The YAML loader skips this field because ID comes from the key.
	ID string `yaml:"-"`
	// Store a name such as Healing Herb, which can have several words
	Name string `yaml:"name"`
	// Reserve a field for the original room
	OrigLocation Location
	// Describe the item
	Description string `yaml:"description"`
	// Indicate whether the item can be picked up
	Obtainable bool `yaml:"obtainable"`
	// Reserve a flag for ownership. It does not identify the owner
	Owend bool
	// List the effects this item can have
	Effects []Effect
	// Record whether the item is an enhancer
	Enhancer bool
	// Store the item's rank
	Rank int
}

// Describe one character that belongs to a room
type NPC struct {
	// Show a name such as Captain Roland
	Name string `yaml:"name"`
	// Identify the character's role
	Kind NpcType `yaml:"kind"`
	// Store a short description
	Description string `yaml:"description"`
	// Keep the lines returned by TALK
	Dialogue []string `yaml:"dialogue"`
	// Load this character's combat values
	Stats NPCStats `yaml:"stats"`
	// Keep pointers to the quests this NPC offers
	Quests []*Quest `yaml:"quests"`
}

// Group the combat stats of an NPC
type NPCStats struct {
	// Keep the current health
	HP int `yaml:"hp"`
	// Store how much damage the NPC deals
	Damage int `yaml:"damage"`
}

// Load the configuration or return the first error
func LoadConfig(path string) (*Config, error) {
	// Read the entire YAML file into a byte slice
	data, err := os.ReadFile(path)
	// Check for file access errors
	if err != nil {
		// Return the file error without a config
		return nil, err
	}

	// Reserve the Go value the YAML decoder will fill
	var config Config

	// Pass its address so the decoder can fill the struct
	if err := yaml.Load(data, &config); err != nil {
		// Stop if the YAML could not be decoded
		return nil, err
	}

	// Read each key and its item pointer from the catalog.
	for id, item := range config.Items {
		// Check that the key points to a real item before assigning an ID.
		if item == nil {
			// Stop loading and name the item whose definition is missing.
			return nil, fmt.Errorf("missing definition for item %q", id)
		}
		// Copy the key into the shared item, so INVENTORY can read item.ID later.
		item.ID = id
	}
	// Start with no registered players
	config.Players = make(map[string]*Player)
	// Start with no groups
	config.Groups = make(map[string]*Group)
	// Create an index for the quests found below
	config.Quests = make(map[string]*Quest)

	// Register all NPC quests
	for _, location := range config.World.Locations {
		// Visit every NPC in this room
		for _, npc := range location.Npcs {
			// Visit every quest offered by this NPC
			for _, quest := range npc.Quests {

				// Check for a missing quest object
				if quest == nil {
					// Report the empty quest before reading its fields
					return nil, fmt.Errorf("nil quest found")
				}

				// Require a non-empty quest ID
				if quest.QuestID == "" {
					// Explain why this quest cannot be indexed
					return nil, fmt.Errorf("quest ID cannot be empty")
				}

				// Test whether this ID already points to a quest
				if _, exists := config.Quests[quest.QuestID]; exists {
					// Reject the duplicate instead of replacing an existing quest
					return nil, fmt.Errorf(
						// Include the repeated ID in the error message
						"duplicate quest ID: %s", quest.QuestID,
					)
				}

				// Save the same quest pointer in the index. Changes are shared
				config.Quests[quest.QuestID] = quest
			}
		}
	}

	// Return the address of the completed configuration and no error
	return &config, nil
}
