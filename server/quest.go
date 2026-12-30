package server

import (
	worldcreater "github.com/qa3boos/tap/server/worldcreater"
)




func CheckQuest(p *worldcreater.Player, world *World, act Action) bool {

	if act.Name != p.CurrentQuest.Target {
		return false
	}
	if act.Qtype == worldcreater.Defeat {
		if act.Status == true {
			p.CurrentQuest.Progress++
			if p.CurrentQuest.Required == p.CurrentQuest.Progress {
				p.CurrentQuest.Status = worldcreater.QuestCompleted
				for _, reward := range p.CurrentQuest.Reward{
					p.Inventory = append(p.Inventory, world.W.Items[reward])
				}
				p.CurrentQuest = nil
				return true
			}
		}
	}else if (act.Qtype == worldcreater.Collect){
		p.CurrentQuest.Progress++
		if p.CurrentQuest.Required == p.CurrentQuest.Progress {
			p.CurrentQuest.Status = worldcreater.QuestCompleted
			for _, reward := range p.CurrentQuest.Reward{
				p.Inventory = append(p.Inventory, world.W.Items[reward])
			}
			p.CurrentQuest = nil
			return true
		}
	}
	return false
}