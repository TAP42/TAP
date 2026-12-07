package game

import "log"

// Player is someone in the game: their name, the room they are in, the
// group they belong to and the outbox their connection sends from. The
// room and the group are guarded by the registry lock: read and write
// them only through Registry methods. The outbox belongs to the
// connection, which closes it only after the player has left the
// registry.
type Player struct {
	Name   string
	room   string
	group  *Group // nil when not in a group
	outbox chan<- string
}

// send queues line for player without ever waiting: if their outbox is
// full the line is dropped, so a slow client cannot block the others.
// Callers must hold the registry lock, so the outbox cannot be closed
// while sending.
func (p *Player) send(line string) {
	select {
	case p.outbox <- line:
	default:
		log.Printf("outbox of %s full, line dropped", p.Name)
	}
}
