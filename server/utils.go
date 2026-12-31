package server

import (
	"fmt"
	"math/rand"
	"strings"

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

func handleFightCmd(words []string, p *worldcreater.Player, npc *worldcreater.NPC) string {
	first := strings.ToUpper(words[0])
	var damageInflected string
	var damageTaken string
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
			npc.Stats.HP -= damage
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
		npc.Stats.HP -= p.BaseAttack
		damageInflected = "Base attack succeeded. Damage inflected:  " + fmt.Sprintf("%d", p.BaseAttack)
	case "SPECIALATTACK":
		if len(words) != 1 {
			return Errors["INVALID_ARGS"]
		}
		if p.Stamina < 2 {
			return Errors["INSUFFICIENT_STAMINA"]
		}
		p.Stamina -= 2
		npc.Stats.HP -= p.SpecialAttack
		damageInflected = "Base attack succeeded. Damage inflected:  " + fmt.Sprintf("%d", p.SpecialAttack)
	case "USE":
		if len(words) != 2 {
			return Errors["INVALID_ARGS"]
		}
		damageInflected = useItem(words, p, npc)
	case "FLEE":
		if len(words) == 1 {
			p.Hp = 0
			npc.Stats.HP = 0
			return "Fleed successfully, meow meow!"
		}
	default:
		return Errors["INVALID_CMD"]
	}
	if first != "USE" {
		p.Hp -= npc.Stats.Damage
		damageTaken = fmt.Sprintf("Taken %d damage from %s.", npc.Stats.Damage, npc.Name)
	}
	var s string
	if damageTaken != "" {
		s = damageInflected + "\n" + damageTaken + "\nTurn Ended"
	} else {
		s = damageInflected
	}
	return s
}
