// Define the game data and load it from YAML
package worldcreater

import (
	"fmt"
	"net"
	"os"

	"go.yaml.in/yaml/v4"
)

type EffectType string

const (
	EffectDamage  EffectType = "damage"
	EffectHeal    EffectType = "heal"
	EffectStamina EffectType = "stamina"
)

type QuestStatus string

type QuestType string

const (
	QuestCompleted QuestStatus = "completed"
	QuestActive    QuestStatus = "active"
	QuestAvailable QuestStatus = "available"
)

const (
	Defeat  QuestType = "defeat"
	Collect QuestType = "collect"
)

type NpcType string

const (
	QustGiver NpcType = "quest_giver"
	Enemy     NpcType = "enemy"
	Dialogue  NpcType = "dialogue"
)

type Effect struct {
	Type  EffectType
	Value float64
}

func (e Effect) String() string {
	return fmt.Sprintf("%s with value of %.1f", e.Type, e.Value)
}

type Player struct {
	Con           net.Conn
	Name          string
	Level         int
	Location      string
	Is_connected  bool
	Group         string
	GroupInvites  []string
	Hp            int
	BaseHp        int
	BaseAttack    int
	SpecialAttack int
	Stamina       int
	BaseStamina   int
	Luck          int
	CurrentQuest  *Quest
	Inventory     []*Item
	InFight       bool
	InFightWith   *NPC
}

type PlayerSchema struct {
	Hp            int `yaml:"hp"`
	BaseAttack    int `yaml:"baseAttack"`
	SpecialAttack int `yaml:"specialAttack"`
	Luck          int `yaml:"luck"`
	Stamina       int `yaml:"stamina"`
}

type Group struct {
	Name    string
	Players []string
}

type Config struct {
	World   WorldConfig        `yaml:"world"`
	Pschema PlayerSchema       `yaml:"pschema"`
	Items   map[string]*Item   `yaml:"items"`
	STORY   []Chapters         `yaml:"story"`
	Players map[string]*Player `yaml:"-"`
	Groups  map[string]*Group  `yaml:"-"`
	Quests  map[string]*Quest  `yaml:"-"`
	Floor   int
}

type Quest struct {
	QuestID     string      `yaml:"quest_id"`
	Status      QuestStatus `yaml:"status"`
	Floor       int         `yaml:"floor"`
	Qtype       QuestType   `yaml:"qtype"`
	Description string      `yaml:"description"`
	Target      string      `yaml:"target"`
	Required    int         `yaml:"required"`
	Reward      []string    `yaml:"reward"`
	Progress    int         `yaml:"-"`
}

type WorldConfig struct {
	Locations map[string]Location `yaml:"locations"`
}

type Location struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Floor       int               `yaml:"floor"`
	Exits       map[string]string `yaml:"exits"`
	Npcs        map[string]*NPC   `yaml:"npcs"`
	Items       []string          `yaml:"items"`
	Players     []string
}

type Item struct {
	ID           string `yaml:"-"`
	Name         string `yaml:"name"`
	Bound        string `yaml:"bound"`
	OrigLocation Location
	Description  string `yaml:"description"`
	Usable       bool   `yaml:"usable"`
	Effect       Effect
	Enhancer     bool
	Rank         int
}

type NPC struct {
	Name        string   `yaml:"name"`
	Kind        NpcType  `yaml:"kind"`
	Description string   `yaml:"description"`
	Dialogue    []string `yaml:"dialogue"`
	Stats       NPCStats `yaml:"stats"`
	Quests      []*Quest `yaml:"quests"`
}

type Chapters struct {
	Script string `yaml:"script"`
}

type NPCStats struct {
	BaseHp int `yaml:"hp"`
	Damage int `yaml:"damage"`
	CurHp  int
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var config Config
	if err := yaml.Load(data, &config); err != nil {
		return nil, err
	}
	for id, item := range config.Items {
		if item == nil {
			return nil, fmt.Errorf("missing definition for item %q", id)
		}
		item.ID = id
	}
	config.Players = make(map[string]*Player)
	config.Groups = make(map[string]*Group)
	config.Quests = make(map[string]*Quest)
	config.Floor = 1
	for _, location := range config.World.Locations {
		for _, npc := range location.Npcs {
			for _, quest := range npc.Quests {
				if quest == nil {
					return nil, fmt.Errorf("nil quest found")
				}
				if quest.QuestID == "" {
					return nil, fmt.Errorf("quest ID cannot be empty")
				}
				if _, exists := config.Quests[quest.QuestID]; exists {
					return nil, fmt.Errorf(
						"duplicate quest ID: %s", quest.QuestID,
					)
				}
				config.Quests[quest.QuestID] = quest
			}
		}
	}
	return &config, nil
}
