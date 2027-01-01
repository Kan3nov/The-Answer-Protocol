package server

import (
	"fmt"
	"math/rand"
	"strings"

	"github.com/qa3boos/tap/server/worldcreater"
	"slices"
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
			npc.Stats.HP -= int(usedItem.Effect.Value)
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

func handleFightCmd(words []string, p *worldcreater.Player, npc *worldcreater.NPC, world *World) (string, bool) {
	first := strings.ToUpper(words[0])
	var damageInflected string
	var damageTaken string
	turn_ended := true
	switch first {
	case "CRITICAL":
		if len(words) != 2 {
			return Errors["INVALID_ARGS"], false
		}
		second := strings.ToUpper(words[1])
		switch second {
		case "BASEATTACK":
			var damage int
			var crit bool
			if p.Stamina < 1 {
				return Errors["INSUFFICIENT_STAMINA"], false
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
			npc.Stats.HP -= damage
			if crit {
				damageInflected = "Critical base attack succeeded. Damage inflected:  " + fmt.Sprintf("%d", damage)
			} else {
				damageInflected = "Critical base attack failed. Damage inflected:  " + fmt.Sprintf("%d", damage)
			}
		case "SPECIALATTACK":
			var damage int
			var crit bool
			if p.Stamina < 2 {
				return Errors["INSUFFICIENT_STAMINA"], false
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
			npc.Stats.HP -= damage
			if crit {
				damageInflected = "Critical special attack succeeded. Damage inflected:  " + fmt.Sprintf("%d", damage)
			} else {
				damageInflected = "Critical special attack failed. Damage inflected:  " + fmt.Sprintf("%d", damage)
			}
		}
	case "BASEATTACK":
		if len(words) != 1 {
			return Errors["INVALID_ARGS"], false
		}
		if p.Stamina < 1 {
			return Errors["INSUFFICIENT_STAMINA"], false
		}
		p.Stamina -= 1
		npc.Stats.HP -= p.BaseAttack
		damageInflected = "Base attack succeeded. Damage inflected:  " + fmt.Sprintf("%d", p.BaseAttack)
	case "SPECIALATTACK":
		if len(words) != 1 {
			return Errors["INVALID_ARGS"], false
		}
		if p.Stamina < 2 {
			return Errors["INSUFFICIENT_STAMINA"], false
		}
		p.Stamina -= 2
		npc.Stats.HP -= p.SpecialAttack
		damageInflected = "Base attack succeeded. Damage inflected:  " + fmt.Sprintf("%d", p.SpecialAttack)
	case "USE":
		if len(words) != 2 {
			return Errors["INVALID_ARGS"], false
		}
		return useItem(words, p, npc), false
	case "FLEE":
		if len(words) == 1 {
			p.Hp = 0
			npc.Stats.HP = 0
			return "Fleed successfully, meow meow!", false
		}
	case "STATUS":
		return fmt.Sprintf("=========Player stats\nHP: %d\nBaseattack Damage: %d\nSpecialattack Damage: %d\n=========Enemy stats\nHP:%d\nDamage: %d", p.Hp, p.BaseAttack, p.SpecialAttack, npc.Stats.HP, npc.Stats.Damage), false

	case "INVENTORY":
		return inventory(p, words, world), false
	default:
		return Errors["INVALID_CMD"], false
	}
	p.Hp -= npc.Stats.Damage
	damageTaken = fmt.Sprintf("Taken %d damage from %s.", npc.Stats.Damage, npc.Name)
	var s string
	if damageTaken != "" {
		s = damageInflected + "\n" + damageTaken + "\nTurn Ended"
	} else {
		s = damageInflected
	}
	return s, turn_ended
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
	for _, item := range p.Inventory{
		if item.Enhancer {
			itemPoint += item.Rank
			item.Enhancer = false
			item.Rank = 0
		}
	}
	dist := DistributeInt(itemPoint + 6, 5)
	p.BaseAttack += dist[0]
	p.SpecialAttack += dist[1]
	p.Stamina += dist[2]
	p.Luck += dist[3]
	p.Hp += dist[4]
	newammount = p.BaseAttack + p.SpecialAttack + p.Stamina + p.Hp + p.Luck
	p.Level+= int((newammount - bammount) / 3)
}


func levelUp(world *World) {
	for _, pStruct := range world.W.Players{
		plevelUp(pStruct)
	}
}