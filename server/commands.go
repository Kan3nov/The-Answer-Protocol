package server

import (
	"bufio"
	"encoding/json"
	"sync"
	"time"

	"fmt"
	"maps"
	"slices"
	"strings"

	worldcreater "github.com/qa3boos/tap/server/worldcreater"
)

type abbrevNPC struct {
	Name        string                `yaml:"name"`
	Description string                `yaml:"description"`
	Stats       worldcreater.NPCStats `yaml:"stats"`
}

type abbrevLoc struct {
	Name        string
	Description string
	Exits       map[string]string
	Items       []string
	Players     []string
	Npcs        map[string]abbrevNPC
}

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
	"INVALID_GROUP_CMD":     "ERR 403 INVALID_GROUP_CMD",
	"ITEM_NOT_FOUND":        "ERR 404 ITEM_NOT_FOUND",
	"ITEM_NOT_IN_INVENTORY": "ERR 404 ITEM_NOT_IN_INVENTORY",
	"ITEM_NOT_USABLE":       "ERR 404 ITEM_NOT_USABLE",
	"NPC_NOT_FOUND":         "ERR 404 NPC_NOT_FOUND",
	"NPC_NOT_HOSTILE":       "ERR 405 NPC_NOT_HOSTILE",
	"NO_QUEST_AVAILABLE":    "ERR 406 NO_QUEST_AVAILABLE",
	"GROUP_NAME_IN_USE":     "ERR 407 GROUP_NAME_IN_USE",
	"GROUP_NOT_FOUND":       "ERR 408 GROUP_NOT_FOUND",
	"NOT_INVITED":           "ERR 411 NOT_INVITED",
	"PLAYER_NOT_FOUND":      "ERR 412 PLAYER_NOT_FOUND",
	"INVALID_CHAT_SCOPE":    "ERR 501 INVALID_CHAT_SCOPE",
	"UNFIGHTABLE_NPC":       "ERR 601 UNFIGHTABLE_NPC",
	"INSUFFICIENT_STAMINA":  "ERR 602 INSUFFICIENT_STAMINA",
	"CONNECTION_FAILED":     "ERR 900 CONNECTION_FAILED",
	"SEND_FAILED":           "ERR 901 SEND_FAILED",
	"ACTIVE_QUEST":          "ERR 902 PLAYER HAS ACTIVE QUEST",
}

func connect(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if len(words) != 2 {
		return Errors["INVALID_ARGS"]
	} else if _, exists := world.W.Players[words[1]]; exists {
		return Errors["NAME_IN_USE"]
	} else if p.Name != "" {
		return Errors["ALREADY_CONNECTED"]
	}
	p.Name = words[1]
	p.Is_connected = true
	location := world.W.World.Locations["start"]
	location.Players = append(location.Players, p.Name)
	world.W.World.Locations["start"] = location
	world.W.Players[p.Name] = p
	p.Location = "start"
	p.BaseAttack = world.W.Pschema.BaseAttack
	p.SpecialAttack = world.W.Pschema.SpecialAttack
	p.Hp = world.W.Pschema.Hp
	p.Luck = world.W.Pschema.Luck
	p.Stamina = world.W.Pschema.Stamina
	sendEvent(p, "EVT STATS players="+fmt.Sprintf("%d", len(world.W.Players)), world, "global")
	return "OK connected"
}

func quit(p *worldcreater.Player, words []string, world *World) string {
	if len(words) != 1 {
		return Errors["INVALID_ARGS"]
	}
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if !p.Is_connected || world.W.Players[p.Name] != p {
		return "OK bye"
	}
	location := world.W.World.Locations[p.Location]
	dropAllItems(p, &location)
	location.Players = slices.DeleteFunc(location.Players, func(name string) bool {
		return name == p.Name
	})
	world.W.World.Locations[p.Location] = location
	leaveGroupLocked(p, world)
	p.Is_connected = false
	delete(world.W.Players, p.Name)
	return "OK bye"
}

func leaveGroupLocked(p *worldcreater.Player, world *World) {
	group := world.W.Groups[p.Group]
	if group == nil {
		return
	}
	group.Players = slices.DeleteFunc(group.Players, func(name string) bool {
		return name == p.Name
	})
	if len(group.Players) == 0 {
		delete(world.W.Groups, group.Name)
	}
	p.Group = ""
}

func who(words []string, world *World) string {
	if len(words) != 1 {
		return Errors["INVALID_ARGS"]
	}
	world.Mutex.Lock()
	nPlayers := len(world.W.Players)
	world.Mutex.Unlock()
	return fmt.Sprintf("OK players=%d", nPlayers)
}

func makeAbrevLoc(location worldcreater.Location) abbrevLoc {
	var new_loc abbrevLoc
	new_loc.Name = location.Name
	new_loc.Description = location.Description
	new_loc.Exits = location.Exits
	new_loc.Items = location.Items
	new_loc.Players = location.Players
	new_loc.Npcs = make(map[string]abbrevNPC)
	for name, npc := range location.Npcs {
		new_npc := abbrevNPC{
			Name:        npc.Name,
			Description: npc.Description,
			Stats:       npc.Stats,
		}
		new_loc.Npcs[name] = new_npc
	}
	return new_loc
}

func look(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	} else if len(words) != 1 {
		return Errors["102"]
	}
	location := world.W.World.Locations[p.Location]
	var avItems []string
	for _, item := range location.Items {
		if world.W.Items[item].Bound == "" {
			avItems = append(avItems, item)
		} else if p.CurrentQuest != nil && p.CurrentQuest.QuestID == world.W.Items[item].Bound {
			avItems = append(avItems, item)
		}
	}
	aviLocation := make(map[string]string)
	for locDir, locName := range location.Exits {
		if world.W.World.Locations[locName].Floor <= world.W.Floor {
			aviLocation[locDir] = locName
		}
	}
	new_loc := makeAbrevLoc(location)
	new_loc.Items = avItems
	new_loc.Exits = aviLocation
	loc_info, _ := json.MarshalIndent(new_loc, "", "    ")
	return "OK " + string(loc_info)
}

func move(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	directions := []string{"north", "south", "east", "west"}
	old_room := world.W.World.Locations[p.Location]
	old_room_title := p.Location
	location := world.W.World.Locations[p.Location]
	aviLocation := make(map[string]string)
	for locDir, locName := range location.Exits {
		if world.W.World.Locations[locName].Floor <= world.W.Floor {
			aviLocation[locDir] = locName
		}
	}
	keys := slices.Collect(maps.Keys(aviLocation))
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	} else if len(words) != 2 {
		return Errors["INVALID_ARGS"]
	} else if dir := strings.ToLower(words[1]); !slices.Contains(directions, dir) {
		return Errors["INVALID_DIR"]
	} else if _, ok := old_room.Exits[dir]; !ok {
		return Errors["NO_EXIT"]
	} else if !slices.Contains(keys, dir) {
		return Errors["NO_EXIT"]
	} else {
		new_room_title := old_room.Exits[strings.ToLower(dir)]
		new_room := world.W.World.Locations[new_room_title]
		old_room.Players = slices.DeleteFunc(old_room.Players, func(name string) bool {
			return name == p.Name
		})
		new_room.Players = append(new_room.Players, p.Name)
		world.W.World.Locations[new_room_title] = new_room
		world.W.World.Locations[old_room_title] = old_room
		sendEvent(p, "EVT ROOM PRESENCE LEAVE "+p.Name, world, "room")
		p.Location = new_room_title
		sendEvent(p, "EVT ROOM PRESENCE ENTER "+p.Name, world, "room")
		return "OK room=" + new_room_title
	}
}

func groupManage(p *worldcreater.Player, words []string, world *World) string {
	if p.Name == "" {
		return Errors["USER_NOT_CONNECTED"]
	}
	switch strings.ToUpper(words[1]) {
	case "CREATE":
		return groupCreate(p, words, world)
	case "JOIN":
		return groupJoin(p, words, world)
	case "LEAVE":
		return groupLeave(p, words, world)
	case "INVITE":
		return groupInvite(p, words, world)
	case "INFO":
		return groupInfo(p, words, world)
	default:
		return Errors["INVALID_GROUP_CMD"]
	}
}

func groupCreate(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if len(words) != 3 {
		return Errors["INVALID_ARGS"]
	} else if p.Group != "" {
		return Errors["ALREADY_IN_GROUP"]
	} else if groupName := words[2]; slices.Contains(slices.Collect(maps.Keys(world.W.Groups)), groupName) {
		return Errors["GROUP_NAME_IN_USE"]
	} else {
		group := worldcreater.Group{Name: groupName, Players: []string{p.Name}}
		p.Group = groupName
		world.W.Groups[groupName] = &group
		return fmt.Sprintf("OK group=%s", groupName)
	}
}

func groupJoin(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if len(words) != 3 {
		return Errors["INVALID_ARGS"]
	} else if p.Group != "" {
		return Errors["ALREADY_IN_GROUP"]
	} else if groupName := words[2]; !slices.Contains(slices.Collect(maps.Keys(world.W.Groups)), groupName) {
		return Errors["GROUP_NOT_FOUND"]
	} else if !slices.Contains(p.GroupInvites, groupName) {
		return Errors["NOT_INVITED"]
	} else {
		group := world.W.Groups[groupName]
		group.Players = append(group.Players, p.Name)
		p.Group = groupName
		sendEvent(p,
			fmt.Sprintf("EVT GROUP JOIN %s", p.Name),
			world, "group")
		return fmt.Sprintf("OK group=%s", groupName)
	}
}

func groupInvite(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if len(words) != 3 {
		return Errors["INVALID_ARGS"]
	} else if p.Group == "" {
		return Errors["NOT_IN_GROUP"]
	} else if playerName := words[2]; !slices.Contains(slices.Collect(maps.Keys(world.W.Players)), playerName) {
		return Errors["PLAYER_NOT_FOUND"]
	} else {
		player := world.W.Players[playerName]
		player.GroupInvites = append(player.GroupInvites, p.Group)
		sendEvent(player,
			fmt.Sprintf("EVT GROUP INVITE [%s] from %s", p.Group, p.Name),
			world, "player")
		return "OK"
	}
}

func groupLeave(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if len(words) != 2 {
		return Errors["INVALID_ARGS"]
	} else if p.Group == "" {
		return Errors["NOT_IN_GROUP"]
	} else {
		sendEvent(p,
			fmt.Sprintf("EVT GROUP LEAVE %s", p.Name),
			world, "group")
		group := world.W.Groups[p.Group]
		group.Players = slices.DeleteFunc(group.Players, func(name string) bool {
			return name == p.Name
		})
		if len(group.Players) == 0 {
			delete(world.W.Groups, group.Name)
		}
		p.Group = ""
		return "OK"
	}
}

func groupInfo(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if len(words) != 2 {
		return Errors["INVALID_ARGS"]
	} else if p.Group == "" {
		return Errors["NOT_IN_GROUP"]
	} else {
		group := world.W.Groups[p.Group]
		info, _ := json.MarshalIndent(*group, "", "    ")
		return string(info)
	}
}

func chatManage(p *worldcreater.Player, words []string, world *World) string {
	if p.Name == "" {
		return Errors["USER_NOT_CONNECTED"]
	} else if len(words) < 3 {
		return Errors["INVALID_ARGS"]
	}
	switch strings.ToUpper(words[1]) {
	case "GLOBAL":
		return chatGlobal(p, words, world)
	case "ROOM":
		return chatRoom(p, words, world)
	case "GROUP":
		return chatGroup(p, words, world)
	default:
		return Errors["INVALID_CHAT_SCOPE"]
	}
}

func sendEvent(p *worldcreater.Player, event string, world *World, scope string) {
	var wg sync.WaitGroup
	switch scope {
	case "global":
		players := world.W.Players
		fmt.Println(slices.Collect(maps.Keys(players)))
		for _, player := range players {
			wg.Go(func() { sendMsg(player.Con, "event", event) })
		}
	case "group":
		if p.Group == "" {
			return
		}
		players := world.W.Players
		group := world.W.Groups[p.Group]
		for _, player := range players {
			if slices.Contains(group.Players, player.Name) {
				wg.Go(func() { sendMsg(player.Con, "event", event) })
			}
		}
	case "room":
		players := world.W.Players
		room := world.W.World.Locations[p.Location]
		for _, player := range players {
			if slices.Contains(room.Players, p.Name) {
				wg.Go(func() { sendMsg(player.Con, "event", event) })
			}
		}
	case "player":
		wg.Go(func() { sendMsg(p.Con, "event", event) })
	}
	wg.Wait()
}

func chatGlobal(p *worldcreater.Player, words []string, world *World) string {
	var wg sync.WaitGroup
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	players := world.W.Players
	for _, player := range players {
		message := fmt.Sprintf("EVT GLOBAL CHAT [%s]: %s", p.Name, strings.Join(words[2:], " "))
		wg.Go(func() { sendMsg(player.Con, "event", message) })
	}
	wg.Wait()
	return "OK"
}

func chatGroup(p *worldcreater.Player, words []string, world *World) string {
	var wg sync.WaitGroup
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if p.Group == "" {
		return Errors["NOT_IN_GROUP"]
	}
	players := world.W.Players
	group := world.W.Groups[p.Group]
	for _, player := range players {
		if slices.Contains(group.Players, player.Name) {
			message := fmt.Sprintf("EVT GROUP CHAT [%s]: %s", p.Name, strings.Join(words[2:], " "))
			wg.Go(func() { sendMsg(player.Con, "event", message) })
		}
	}
	wg.Wait()
	return "OK"
}

func chatRoom(p *worldcreater.Player, words []string, world *World) string {
	var wg sync.WaitGroup
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	players := world.W.Players
	room := world.W.World.Locations[p.Location]
	for _, player := range players {
		if slices.Contains(room.Players, p.Name) {
			message := fmt.Sprintf("EVT ROOM CHAT [%s]: %s", p.Name, strings.Join(words[2:], " "))
			wg.Go(func() { sendMsg(player.Con, "event", message) })
		}
	}
	wg.Wait()
	return "OK"
}

func showStatus(p *worldcreater.Player) string {
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	}
	data := struct {
		Level         int    `json:"Level"`
		HP            int    `json:"HP"`
		BaseAttack    int    `json:"BaseAttack"`
		SpecialAttack int    `json:"SpecialAttack"`
		Luck          int    `json:"Luck"`
		CurrentQuest  string `json:"CurrentQuest"`
	}{
		Level:         p.Level,
		HP:            p.Hp,
		BaseAttack:    p.BaseAttack,
		SpecialAttack: p.SpecialAttack,
		Luck:          p.Luck,
		CurrentQuest: func() string {
			if p.CurrentQuest != nil {
				return p.CurrentQuest.Description
			}
			return "No active quest"
		}(),
	}
	result, _ := json.MarshalIndent(data, "", "    ")
	return "OK " + string(result)
}

func Talk(p *worldcreater.Player, words []string, world *World) string {
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	}
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	for locName, value := range world.W.World.Locations {
		if locName == p.Location {
			for npc, npcValue := range value.Npcs {
				if npc == words[1] {
					logInfo.Printf(`Player %s talked to NPC "%s"`, p.Name, npc)
					return strings.Join(npcValue.Dialogue, "\n>")
				}
			}
			return Errors["NPC_NOT_FOUND"]
		}
	}
	return Errors["NPC_NOT_FOUND"]
}

func questLists(p *worldcreater.Player, world *World) string {
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	}
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	type QuestInfo struct {
		QuestID  string `json:"quest_id"`
		Status   string `json:"status"`
		Progress string `json:"progress"`
	}
	var filteredQuests []QuestInfo
	for _, val := range world.W.Quests {
		if val.Status == "active" || val.Status == "completed" {
			data := QuestInfo{
				QuestID:  val.QuestID,
				Status:   string(val.Status),
				Progress: fmt.Sprintf("%d/%d", val.Progress, val.Required),
			}
			filteredQuests = append(filteredQuests, data)
		}
	}
	if len(filteredQuests) == 0 {
		return "No active or completed quests"
	}
	result, _ := json.MarshalIndent(filteredQuests, "", "    ")
	return "OK " + string(result)
}

func getQuest(p *worldcreater.Player, words []string, world *World) string {
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	}
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	type Quest struct {
		QuestID     string   `json:"quest_id"`
		Description string   `json:"description"`
		Reward      []string `json:"reward"`
		Status      string   `json:"status"`
	}
	if p.CurrentQuest != nil {
		return Errors["ACTIVE_QUEST"]
	}
	if len(words) < 2 {
		return Errors["INVALID_ARGS"]
	}
	for locName, locStruct := range world.W.World.Locations {
		if locName == p.Location {
			for npcName, npcStruct := range locStruct.Npcs {
				if npcName == words[1] {
					for _, aviQuest := range npcStruct.Quests {
						if aviQuest.Status == "available" && aviQuest.Floor <= world.W.Floor {
							data := Quest{
								QuestID:     aviQuest.QuestID,
								Description: aviQuest.Description,
								Reward:      aviQuest.Reward,
								Status:      string(aviQuest.Status),
							}
							p.CurrentQuest = aviQuest
							aviQuest.Status = "active"
							result, _ := json.MarshalIndent(data, "", "    ")
							logInfo.Printf(`Player %s took a quest from "%s"`, p.Name, npcName)
							return "OK " + string(result)
						}
					}
					return Errors["NO_QUEST_AVAILABLE"]
				}
			}
			return Errors["NPC_NOT_FOUND"]
		}
	}
	return "UNDEFIND ERROR"
}

func inventory(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	}
	if len(words) > 1 {
		return Errors["INVALID_ARGS"]
	}
	itemIDs := []string{}
	for _, item := range p.Inventory {
		if item != nil {
			itemIDs = append(itemIDs, item.ID)
		}
	}
	data, _ := json.Marshal(itemIDs)
	return "OK " + string(data)
}

func take(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	if !p.Is_connected {
		world.Mutex.Unlock()
		return Errors["USER_NOT_CONNECTED"]
	}
	if len(words) != 2 {
		world.Mutex.Unlock()
		return Errors["INVALID_ARGS"]
	}
	location := world.W.World.Locations[p.Location]
	var avItems []string
	for _, item := range location.Items {
		if world.W.Items[item].Bound == "" {
			avItems = append(avItems, item)
		} else if p.CurrentQuest != nil && p.CurrentQuest.QuestID == world.W.Items[item].Bound {
			avItems = append(avItems, item)
		}
	}
	itemID := words[1]
	itemIndex := -1
	for index, currentID := range location.Items {
		if currentID == itemID && slices.Contains(avItems, currentID) {
			itemIndex = index
			break
		}
	}
	if itemIndex == -1 {
		world.Mutex.Unlock()
		return Errors["ITEM_NOT_FOUND"]
	}
	item, exists := world.W.Items[itemID]
	if !exists || item == nil {
		world.Mutex.Unlock()
		return Errors["ITEM_NOT_FOUND"]
	}
	p.Inventory = append(p.Inventory, item)
	location.Items = slices.Delete(location.Items, itemIndex, itemIndex+1)
	world.W.World.Locations[p.Location] = location
	var questID string
	if p.CurrentQuest != nil {
		questID = p.CurrentQuest.QuestID
	}
	world.Mutex.Unlock()
	if CheckQuest(p, world, Action{Qtype: worldcreater.Collect, Name: itemID}) {
		s := fmt.Sprintf("CHAT GLOBAL %s completed %s quest successfully", p.Name, questID)
		chatGlobal(p, strings.Split(s, " "), world)
	}
	if checkFloor(world) {
		s := fmt.Sprintf("CHAT GLOBAL floor %d now is open, let's discover the new world", world.W.Floor)
		chatGlobal(p, strings.Split(s, " "), world)
		s2 := fmt.Sprintf("CHAT GLOBAL [New story chapter] \n %s", world.W.STORY[world.W.Floor-2].Script)
		chatGlobal(p, strings.Split(s2, " "), world)
	}
	logInfo.Printf(`Player %s took the item "%s" in room: "%s"`, p.Name, itemID, p.Location)
	return "OK taken=" + itemID
}

func drop(p *worldcreater.Player, words []string, world *World) string {
	world.Mutex.Lock()
	defer world.Mutex.Unlock()
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	}
	if len(words) != 2 {
		return Errors["INVALID_ARGS"]
	}
	itemID := words[1]
	roomID := p.Location
	room := world.W.World.Locations[roomID]
	itemIndex := -1
	for index, item := range p.Inventory {
		if item != nil && item.ID == itemID {
			itemIndex = index
			break
		}
	}
	if itemIndex == -1 {
		return Errors["ITEM_NOT_IN_INVENTORY"]
	}
	room.Items = append(room.Items, itemID)
	p.Inventory = slices.Delete(p.Inventory, itemIndex, itemIndex+1)
	world.W.World.Locations[roomID] = room
	logInfo.Printf(`Player %s dropped the item "%s" in room: "%s"`, p.Name, itemID, p.Location)
	return "OK dropped=" + itemID
}

func dropAllItems(p *worldcreater.Player, room *worldcreater.Location) {
	for _, item := range p.Inventory {
		if item != nil {
			room.Items = append(room.Items, item.ID)
		}
	}
	p.Inventory = nil
}

func fight(p *worldcreater.Player, words []string, world *World) string {
	if !p.Is_connected {
		return Errors["USER_NOT_CONNECTED"]
	}
	var npc worldcreater.NPC
	var player worldcreater.Player = *p
	location := world.W.World.Locations[p.Location]
	if len(words) != 2 {
		return Errors["INVALID_ARGS"]
	}
	for npcName, npcStruct := range location.Npcs {
		if npcName == words[1] {
			npc = *npcStruct
		}
	}
	if npc.Name == "" {
		return Errors["NPC_NOT_FOUND"]
	}
	if npc.Kind != worldcreater.Enemy {
		return Errors["UNFIGHTABLE_NPC"]
	}
	msgReceiver := MsgReceiver{bufio.NewReader(p.Con), p.Con}
	sendMsg(p.Con, "response", "Entered a fight with "+npc.Name)
	logInfo.Printf(`Player %s began a fight session with "%s"`, p.Name, npc.Name)
	for {
		msg, _ := ReceiveMsg(msgReceiver)
		if strings.TrimSpace(msg.Type) == "ping" {
			p.Con.SetReadDeadline(time.Now().Add(15 * time.Second))
			continue
		}
		words := split(msg.Body)
		turn_info, turn_ended := handleFightCmd(words, &player, &npc, world)
		result := ""
		if npc.Stats.HP <= 0 && player.Hp <= 0 {
			result = "It's a draw!!"
			logInfo.Printf("Player %s drew with NPC \"%s\"", p.Name, npc.Name)
		} else if npc.Stats.HP <= 0 {
			result = "You win! " + npc.Name + " has been defeated"
			logInfo.Printf("Player %s won over NPC \"%s\"", p.Name, npc.Name)
			if CheckQuest(p, world, Action{worldcreater.Defeat, npc.Name, true}) {
				eventMsg := fmt.Sprintf("CHAT GLOBAL %s has completed the quest: %s", p.Name, p.CurrentQuest.QuestID)
				chatGlobal(p, split(eventMsg), world)
			}
			if checkFloor(world) {
				s := fmt.Sprintf("CHAT GLOBAL floor %d now is open, let's discover the new world", world.W.Floor)
				chatGlobal(p, strings.Split(s, " "), world)
				s2 := fmt.Sprintf("CHAT GLOBAL[New story chapter]\n %s", world.W.STORY[world.W.Floor-2].Script)
				chatGlobal(p, strings.Split(s2, " "), world)
			}
		} else if player.Hp <= 0 {
			logInfo.Printf("Player %s losed to NPC \"%s\"", p.Name, npc.Name)
			result = "You lose"
		}
		if result != "" {
			return turn_info + "\nResult: " + result
		}
		if turn_ended {
			player.Stamina += 1
		}
		sendMsg(p.Con, "response", turn_info)
	}
}
