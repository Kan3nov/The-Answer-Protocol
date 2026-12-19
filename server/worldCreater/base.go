package worldcreater

import (
	"net"
	"os"

	"go.yaml.in/yaml/v4"
)

type Player struct {
	Con          net.Conn
	Name         string
	Location     string
	Is_connected bool
	Group        string
	GroupInvites []string
}

type Group struct {
	Name    string
	Players []string
}

type Config struct {
	World   WorldConfig     `yaml:"world"`
	Items   map[string]Item `yaml:"items"`
	NPCs    map[string]NPC  `yaml:"npcs"`
	Players map[string]*Player
	Groups  map[string]*Group
}

type WorldConfig struct {
	Locations map[string]Location `yaml:"locations"`
}

type Location struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Exits       map[string]string `yaml:"exits"`
	Spawns      []Spawn           `yaml:"spawns"`
	Items       []string          `yaml:"items"`
	Players     []string
}

type Spawn struct {
	NPCType string `yaml:"npc_type"`
	Count   int    `yaml:"count"`
}

type Item struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Obtainable  bool   `yaml:"obtainable"`
}

type NPC struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Dialogue    []string `yaml:"dialogue"`
	Stats       NPCStats `yaml:"stats"`
}

type NPCStats struct {
	HP int `yaml:"hp"`
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config Config

	err = yaml.Load(data, &config, yaml.WithKnownFields())
	if err != nil {
		return nil, err
	}
	config.Players = make(map[string]*Player)
	config.Groups = make(map[string]*Group)

	return &config, nil
}
