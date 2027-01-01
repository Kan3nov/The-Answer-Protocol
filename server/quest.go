package server

import (
	worldcreater "github.com/qa3boos/tap/server/worldcreater"
)

func CheckQuest(p *worldcreater.Player, world *World, act Action) bool {
	if p.CurrentQuest == nil {
		return false
	} else if act.Name != p.CurrentQuest.Target {
		return false
	}
	switch act.Qtype {
	case worldcreater.Defeat:
		if act.Status == true {
			p.CurrentQuest.Progress++
			logInfo.Printf("Quest %s progess increased", p.CurrentQuest.QuestID)
			if p.CurrentQuest.Required == p.CurrentQuest.Progress {
				p.CurrentQuest.Status = worldcreater.QuestCompleted
				for _, reward := range p.CurrentQuest.Reward {
					p.Inventory = append(p.Inventory, world.W.Items[reward])
				}
				logInfo.Printf("Quest %s has been completed", p.CurrentQuest.QuestID)
				p.CurrentQuest = nil
				return true
			}
		}
	case worldcreater.Collect:
		p.CurrentQuest.Progress++
		if p.CurrentQuest.Required == p.CurrentQuest.Progress {
			p.CurrentQuest.Status = worldcreater.QuestCompleted
			for _, reward := range p.CurrentQuest.Reward {
				p.Inventory = append(p.Inventory, world.W.Items[reward])
			}
			logInfo.Printf("Quest %s has been completed", p.CurrentQuest.QuestID)
			p.CurrentQuest = nil
			return true
		}
	}
	return false
}

func checkFloor(world *World) bool {
	floorFinish := true
	for _, quest := range world.W.Quests {
		if quest.Floor == world.W.Floor && quest.Status != worldcreater.QuestCompleted {
			floorFinish = false
			break
		}
	}
	if floorFinish {
		world.W.Floor++
		levelUp(world)
		return true
	}
	return false
}
