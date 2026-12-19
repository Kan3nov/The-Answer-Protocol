package yamlparser

import (
	"os"

	"go.yaml.in/yaml/v4"
)

type Player struct {
	Name         string
	Location     Location
	Is_connected bool
}

type Config struct {
	World   WorldConfig     `yaml:"world"`
	Items   map[string]Item `yaml:"items"`
	NPCs    map[string]NPC  `yaml:"npcs"`
	Players map[string]*Player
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

	return &config, nil
}
