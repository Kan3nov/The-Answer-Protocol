package server

import (
	"fmt"
	"math/rand"
	"strings"

	"slices"

	"github.com/qa3boos/tap/server/worldcreater"
)

type FightCommand struct {
	TYPE string
	BODY []string
}

func split(str string) []string {
	str = strings.TrimSpace(str)
	words := strings.Fields(str)
	return words
}
func useItem(words []string, p *worldcreater.Player, npc *worldcreater.NPC) string {
	itemName := words[1]
	var usedItem worldcreater.Item
	for _, item := range p.Inventory {
		if itemName == item.Name {
			usedItem = *item
		}
	}
	if usedItem.Name == "" {
		return Errors["ITEM_NOT_IN_INVENTORY"]
	} else if !usedItem.Usable {
		return Errors["ITEM_NOT_USABLE"]
	} else {
		switch usedItem.Effect.Type {
		case worldcreater.EffectDamage:
			npc.Stats.CurHp -= int(usedItem.Effect.Value)
			return fmt.Sprintf("Used %s to deal %d damage", usedItem.Name, int(usedItem.Effect.Value))
		case worldcreater.EffectHeal:
			p.Hp += int(usedItem.Effect.Value)
			return fmt.Sprintf("Used %s to heal %d health points", usedItem.Name, int(usedItem.Effect.Value))
		case worldcreater.EffectStamina:
			p.Stamina += int(usedItem.Effect.Value)
			return fmt.Sprintf("Used %s to increase %d stamina points", usedItem.Name, int(usedItem.Effect.Value))
		}
	}
	return "item corrupted"
}

func handleFightCmd(words []string, p *worldcreater.Player, world *World) string {
	var npc *worldcreater.NPC = p.InFightWith
	first := strings.ToUpper(words[0])
	var damageInflected string
	var damageTaken string
	turn_ended := true
	switch first {
	case "CRITICAL":
		if len(words) != 2 {
			return Errors["INVALID_ARGS"]
		}
		second := strings.ToUpper(words[1])
		switch second {
		case "BASEATTACK":
			var damage int
			var crit bool
			if p.Stamina < 1 {
				return Errors["INSUFFICIENT_STAMINA"]
			}
			p.Stamina -= 1
			chance := rand.Float64()
			if chance > 1-float64(p.Luck*10)/100 {
				crit = true
				damage = int(float64(p.BaseAttack) * (1 + chance))
			} else {
				crit = false
				damage = int(float64(p.BaseAttack) * (1 - chance))
			}
			npc.Stats.CurHp -= damage
			if crit {
				damageInflected = "Critical base attack succeeded. Damage inflected:  " + fmt.Sprintf("%d", damage)
			} else {
				damageInflected = "Critical base attack failed. Damage inflected:  " + fmt.Sprintf("%d", damage)
			}
		case "SPECIALATTACK":
			var damage int
			var crit bool
			if p.Stamina < 2 {
				return Errors["INSUFFICIENT_STAMINA"]
			}
			p.Stamina -= 2
			chance := rand.Float64()
			if chance > 1-float64(p.Luck*10)/100 {
				crit = true
				damage = int(float64(p.SpecialAttack) * (1 + chance))
			} else {
				crit = false
				damage = int(float64(p.SpecialAttack) * (1 - chance))
			}
			npc.Stats.CurHp -= damage
			if crit {
				damageInflected = "Critical special attack succeeded. Damage inflected:  " + fmt.Sprintf("%d", damage)
			} else {
				damageInflected = "Critical special attack failed. Damage inflected:  " + fmt.Sprintf("%d", damage)
			}
		}
	case "BASEATTACK":
		if len(words) != 1 {
			return Errors["INVALID_ARGS"]
		}
		if p.Stamina < 1 {
			return Errors["INSUFFICIENT_STAMINA"]
		}
		p.Stamina -= 1
		npc.Stats.CurHp -= p.BaseAttack
		damageInflected = "Base attack succeeded. Damage inflected:  " + fmt.Sprintf("%d", p.BaseAttack)
	case "SPECIALATTACK":
		if len(words) != 1 {
			return Errors["INVALID_ARGS"]
		}
		if p.Stamina < 2 {
			return Errors["INSUFFICIENT_STAMINA"]
		}
		p.Stamina -= 2
		npc.Stats.CurHp -= p.SpecialAttack
		damageInflected = "Base attack succeeded. Damage inflected:  " + fmt.Sprintf("%d", p.SpecialAttack)
	case "USE":
		if len(words) != 2 {
			return Errors["INVALID_ARGS"]
		}
		turn_ended = false
		damageInflected = useItem(words, p, npc)
	case "FLEE":
		if len(words) != 1 {
			return Errors["INVALID_ARGS"]
		}
		p.Hp = 0
		npc.Stats.CurHp = 0
		turn_ended = false
		damageInflected = "Fleed successfully, meow meow!"
		p.BaseHp -= 10
		if p.BaseHp <= 0 {
			p.BaseHp = 10
		}
	case "STATUS":
		if len(words) != 1 {
			return Errors["INVALID_ARGS"]
		}
		turn_ended = false
		damageInflected = fmt.Sprintf("In Combat\n=========Player Stats\nHP: %d\nBase Attack Damage: %d\n"+
			"Special Attack Damage: %d\nLuck: %d\nStamina: %d\n=========Enemy Stats\nHp:%d\nDamage: %d",
			p.Hp, p.BaseAttack, p.SpecialAttack, p.Luck, p.Stamina,
			npc.Stats.CurHp, npc.Stats.Damage)
	case "INVENTORY":
		turn_ended = false
		return inventory(p, words, world)
	case "INSPECT":
		turn_ended = false
		return inspect(p, words)
	default:
		turn_ended = false
		return Errors["INVALID_CMD"]
	}
	if turn_ended {
		p.Hp -= npc.Stats.Damage
		damageTaken = fmt.Sprintf("Taken %d damage from %s.", npc.Stats.Damage, npc.Name)
	}
	var s string
	if turn_ended {
		s = damageInflected + "\n" + damageTaken + "\nTurn Ended"
	} else {
		s = damageInflected
	}
	result := ""
	endGame := false
	if npc.Stats.CurHp <= 0 && p.Hp <= 0 {
		endGame = true
		result = "It's a draw!!"
		msg := fmt.Sprintf("Player %s drew with NPC \"%s\"", p.Name, npc.Name)
		logInfo.Print(msg)
		msg = "EVT GROUP COMBAT " + msg
		sendEvent(p, msg, world, "group")
	} else if npc.Stats.CurHp <= 0 {
		endGame = true
		result = "You win! " + npc.Name + " has been defeated"
		msg := fmt.Sprintf("Player %s won over NPC \"%s\"", p.Name, npc.Name)
		logInfo.Print(msg)
		msg = "EVT GROUP COMBAT " + msg
		sendEvent(p, msg, world, "group")
		questId := ""
		if p.CurrentQuest != nil {
			questId = p.CurrentQuest.QuestID
		}
		if CheckQuest(p, world, Action{worldcreater.Defeat, npc.Name, true}) {
			eventMsg := fmt.Sprintf("CHAT GLOBAL %s has completed the quest: %s", p.Name, questId)
			chatGlobal(p, split(eventMsg), world)
		}
		if checkFloor(world) {
			s := fmt.Sprintf("CHAT GLOBAL floor %d now is open, let's discover the new world", world.W.Floor)
			chatGlobal(p, strings.Split(s, " "), world)
			s2 := fmt.Sprintf("CHAT GLOBAL[New story chapter]\n %s", world.W.STORY[world.W.Floor-2].Script)
			chatGlobal(p, strings.Split(s2, " "), world)
		}
	} else if p.Hp <= 0 {
		endGame = true
		msg := fmt.Sprintf("Player %s losed to NPC \"%s\"", p.Name, npc.Name)
		logInfo.Print(msg)
		msg = "EVT GROUP COMBAT " + msg
		sendEvent(p, msg, world, "group")
		result = "You lose"
		p.BaseHp -= 10
		if p.BaseHp <= 0 {
			p.BaseHp = 10
		}
	}
	if result != "" {
		s += "\nFight Finished. Result: " + result
	}
	if turn_ended {
		p.Stamina += p.BaseStamina
	}
	if endGame {
		p.Hp = p.BaseHp
		p.Stamina = p.BaseStamina
		p.InFight = false
		p.InFightWith = nil
		npc.Stats.CurHp = npc.Stats.BaseHp
	}
	return s
}

func DistributeInt(total, n int) []int {
	if n <= 0 {
		return nil
	}
	if n == 1 {
		return []int{total}
	}

	cuts := make([]int, n-1)
	for i := range cuts {
		cuts[i] = rand.Intn(total + 1)
	}

	slices.Sort(cuts)

	groups := make([]int, n)
	prev := 0
	for i, cut := range cuts {
		groups[i] = cut - prev
		prev = cut
	}
	groups[n-1] = total - prev

	return groups
}

func plevelUp(p *worldcreater.Player) {
	var bammount int
	var newammount int
	bammount = p.BaseAttack + p.SpecialAttack + p.Stamina + p.Hp + p.Luck
	var itemPoint int
	for _, item := range p.Inventory {
		if item.Enhancer {
			itemPoint += item.Rank
			item.Enhancer = false
			item.Rank = 0
		}
	}
	dist := DistributeInt(itemPoint+6, 5)
	p.BaseAttack += dist[0]
	p.SpecialAttack += dist[1]
	p.Stamina += dist[2]
	p.Luck += dist[3]
	p.Hp += dist[4]
	newammount = p.BaseAttack + p.SpecialAttack + p.Stamina + p.Hp + p.Luck
	p.Level += int((newammount - bammount) / 3)
}

func levelUp(world *World) {
	for _, pStruct := range world.W.Players {
		plevelUp(pStruct)
	}
}
