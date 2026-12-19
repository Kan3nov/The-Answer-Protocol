package server

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	yamlparser "github.com/qa3boos/tap/server/yamlParser"
)

var Errors = map[string]string{
	"INVALID_CMD":           "ERR 101 INVALID_CMD",
	"INVALID_ARGS":          "ERR 102 INVALID_ARGS",
	"NAME_IN_USE":           "ERR 201 NAME_IN_USE",
	"ALREADY_CONNECTED":     "ERR 202 ALREADY_CONNECTED",
	"USER_NOT_CONNECTED":    "ERR 203 USER_NOT_CONNECTED",
	"NO_EXIT":               "ERR 301 NO_EXIT",
	"INVALID_DIR":           "ERR 302 INVALID_DIR",
	"NOT_IN_GROUP":          "ERR 401 NOT_IN_GROUP",
	"ALREADY_IN_GROUP":      "ERR 402 ALREADY_IN_GROUP",
	"ITEM_NOT_FOUND":        "ERR 404 ITEM_NOT_FOUND",
	"ITEM_NOT_IN_INVENTORY": "ERR 404 ITEM_NOT_IN_INVENTORY",
	"NPC_NOT_FOUND":         "ERR 404 NPC_NOT_FOUND",
	"NPC_NOT_HOSTILE":       "ERR 405 NPC_NOT_HOSTILE",
	"NO_QUEST_AVAILABLE":    "ERR 406 NO_QUEST_AVAILABLE",
	"CONNECTION_FAILED":     "ERR 900 CONNECTION_FAILED",
	"SEND_FAILED":           "ERR 901 SEND_FAILED",
}

func connect(p *yamlparser.Player, words []string, world *World) string {
	var names []string = slices.Collect(maps.Keys(world.w.Players))
	if len(words) != 2 {
		return Errors["INVALID_ARGS"]
	} else if slices.Contains(names, words[1]) {
		return Errors["NAME_IN_USE"]
	} else if p.Name != "" {
		return Errors["ALREADY_CONNECTED"]
	}
	p.Name = words[1]
	p.Is_connected = true

	world.mutex.Lock()
	location := world.w.World.Locations["start"]
	location.Players = append(location.Players, p.Name)
	world.w.World.Locations["start"] = location
	world.w.Players[p.Name] = p
	p.Location = "start"
	world.mutex.Unlock()

	return "Ok connected"
}

func quit(p *yamlparser.Player, words []string, world *World) string {
	if len(words) != 1 {
		return Errors["INVALID_ARGS"]
	} else if p.Is_connected {
		world.mutex.Lock()
		delete(world.w.Players, p.Name)
		world.mutex.Unlock()
	}
	return "OK bye"
}

func who(words []string, world *World) string {
	if len(words) != 1 {
		return Errors["INVALID_ARGS"]
	}
	world.mutex.Lock()
	nPlayers := len(world.w.Players)
	world.mutex.Unlock()
	return fmt.Sprintf("OK players=%d", nPlayers)
}

func look(p *yamlparser.Player, words []string, world *World) string {
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	} else if len(words) != 1 {
		return Errors["102"]
	}
	world.mutex.Lock()
	location := world.w.World.Locations[p.Location]
	loc_info, _ := json.MarshalIndent(location, "", "    ")
	world.mutex.Unlock()
	return string(loc_info)
}

func move(p *yamlparser.Player, words []string, world *World) string {
	directions := []string{"north", "south", "east", "west"}
	old_room := world.w.World.Locations[p.Location]
	old_room_title := p.Location
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	} else if len(words) != 2 {
		return Errors["INVALID_ARGS"]
	} else if dir := strings.ToLower(words[1]); !slices.Contains(directions, dir) {
		return Errors["INVALID_DIR"]
	} else if _, ok := old_room.Exits[dir]; !ok {
		return Errors["NO_EXIT"]
	} else {
		world.mutex.Lock()
		new_room_title := old_room.Exits[strings.ToLower(dir)]
		new_room := world.w.World.Locations[new_room_title]
		old_room.Players = slices.DeleteFunc(old_room.Players, func(name string) bool {
			return name == p.Name
		})
		new_room.Players = append(new_room.Players, p.Name)
		world.w.World.Locations[new_room_title] = new_room
		world.w.World.Locations[old_room_title] = old_room
		p.Location = new_room_title
		world.mutex.Unlock()
		return "OK room=" + new_room_title
	}
}
