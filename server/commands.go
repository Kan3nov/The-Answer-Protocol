package server

import "slices"

func connect(p *Player, words []string) string {
	if len(words) != 2 {
		return "ERR 102 INVALID_ARGS"
	}
	if slices.Contains(names, words[1]) {
		return "ERR 201 NAME_IN_USE"
	}
	if p.name != "" {
		return "ERR 202 ALREADY_CONNECTED"
	}
	names = append(names, words[1])
	p.name = words[1]
	return "Ok connected"
}

func quit(p *Player, words []string) string {
	if len(words) != 1 {
		return "ERR 102 INVALID_ARGS"
	}
	idx := slices.Index(names, p.name)
	if idx != -1 {
		names = slices.Delete(names, idx, idx+1)
	}
	return "OK bye"
}
