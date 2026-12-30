package mechanics

import (
	worldcreater "github.com/qa3boos/tap/server/worldcreater"
	server "github.com/qa3boos/tap/server"
)

type action struct {
	qtype worldcreater.QuestType
	name string
	status bool
}



func checkQuest(p *worldcreater.Player, world *server.World, act action) bool {

	if act.name != p.CurrentQuest.Target {
		return false
	}
	if act.qtype == worldcreater.Defeat {
		if act.status == true {
			p.CurrentQuest.Progress++
			if p.CurrentQuest.Required == p.CurrentQuest.Progress {
				return true
			}
		}
	}else if (act.qtype == worldcreater.Collect){
		p.CurrentQuest.Progress++
		if p.CurrentQuest.Required == p.CurrentQuest.Progress {
			return true
		}
	}
	return false
}