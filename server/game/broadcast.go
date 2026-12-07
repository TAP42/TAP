package game

// sendRoomLocked sends line to every player in room except except,
// which may be nil to reach them all. The caller must hold r.mu.
func (r *Registry) sendRoomLocked(room string, except *Player, line string) {
	for _, player := range r.players {
		if player.room == room && player != except {
			player.send(line)
		}
	}
}

// sendAllLocked sends line to every connected player except except,
// which may be nil to reach them all. The caller must hold r.mu.
func (r *Registry) sendAllLocked(except *Player, line string) {
	for _, player := range r.players {
		if player != except {
			player.send(line)
		}
	}
}

// sendGroupLocked sends line to every member of group except except,
// which may be nil to reach them all. The caller must hold r.mu.
func (r *Registry) sendGroupLocked(group *Group, except *Player, line string) {
	for member := range group.members {
		if member != except {
			member.send(line)
		}
	}
}
