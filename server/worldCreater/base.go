package worldcreater

import (
	"net"
	"os"

	"go.yaml.in/yaml/v4"
)

type EffectType string

const (
	EffectDamage       EffectType = "damage"
	EffectAttackBoost  EffectType = "attack_boost"
	EffectHeal         EffectType = "heal"
	EffectFullDefense  EffectType = "full_defense"
	EffectStaminaBoost EffectType = "stamina_boost"
)

type QuestStatus string

const (
	QuestCompleted QuestStatus = "completed"
	QuestActive    QuestStatus = "active"
	QuestAvailable QuestStatus = "available"
)

type NpcType string

const (
	QustGiver NpcType = "quest_giver"
	Enemy     NpcType = "enemy"
)

type Effect struct {
	Type     EffectType
	Value    float64
	Duration int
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
	BaseAttack    int
	SpecialAttack int
	Luck          int
	Inventory     []*Item
}

type PlayerSchema struct {
	Hp            int `yaml:"hp"`
	BaseAttack    int `yaml:"baseAttack"`
	SpecialAttack int `yaml:"specialAttack"`
	Luck          int `yaml:"luck"`
}

type Group struct {
	Name    string
	Players []string
}

type Config struct {
	World   WorldConfig      `yaml:"world"`
	Pschema PlayerSchema     `yaml:"pschema"`
	Items   map[string]*Item `yaml:"items"`
	Players map[string]*Player
	Groups  map[string]*Group
	Quests  map[string]*Quest
}

type Quest struct {
	status      QuestStatus
	Quest_id    string
	Description string
	Reward      []Item
}

type WorldConfig struct {
	Locations map[string]Location `yaml:"locations"`
}

type Location struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Exits       map[string]string `yaml:"exits"`
	Npcs        map[string]NPC    `yaml:"npcs"`
	Items       []string          `yaml:"items"`
	Players     []string
}

type Item struct {
	Name         string `yaml:"name"`
	OrigLocation Location
	Description  string `yaml:"description"`
	Obtainable   bool   `yaml:"obtainable"`
	Owend        bool
	Effects      []Effect
	Enhancer     bool
	Rank         int
}

type NPC struct {
	Name        string   `yaml:"name"`
	Kind        NpcType  `yaml:"kind"`
	Description string   `yaml:"description"`
	Dialogue    []string `yaml:"dialogue"`
	Stats       NPCStats `yaml:"stats"`
}

type NPCStats struct {
	HP     int  `yaml:"hp"`
	Damage int  `yaml:"damage"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config

	err = yaml.Load(data, &config)
	if err != nil {
		return nil, err
	}
	config.Players = make(map[string]*Player)
	config.Groups = make(map[string]*Group)
	config.Quests = make(map[string]*Quest)
	return &config, nil
}
