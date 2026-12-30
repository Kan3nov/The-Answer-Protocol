package server

import (
	"strings"
	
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
func isFightCmd(words []string) FightCommand {
	undefined := FightCommand{
		TYPE: "UNDEFINEDCMD",
		BODY: []string{},
	}
	if len(words) == 0 {
		return undefined
	}
	first := strings.ToUpper(words[0])
	switch first {
	case "CRITICAL":
		if len(words) != 2 {
			return undefined
		}
		second := strings.ToUpper(words[1])
		if second == "BASEATTACK" || second == "SPECIALATTACK" {
			return FightCommand{
				TYPE: "CRITATTACK",
				BODY: words,
			}
		}
	case "BASEATTACK", "SPECIALATTACK":
		if len(words) == 1 {
			return FightCommand{
				TYPE: "ATTACK",
				BODY: words,
			}
		}
	case "USE":
		return FightCommand{
			TYPE: "USE",
			BODY: words,
		}
	case "FLEE":
		if len(words) == 1 {
			return FightCommand{
				TYPE: "FLEE",
				BODY: words,
			}
		}
	}
	return undefined
}

