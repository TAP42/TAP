package game

import "github.com/TAP42/TAP/world"

func (r *Registry) move(
	player *Player,
	locations map[string]world.Location,
	direction string,
) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	currentRoom := locations[player.room]
	destination, ok := currentRoom.Exits[direction]
	if !ok {
		return "", ErrNoExit
	}
	player.room = destination
	return destination, nil
}
