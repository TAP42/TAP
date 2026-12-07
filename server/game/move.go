package game

import "github.com/TAP42/TAP/world"

// Move sends player through the exit of their room in direction and
// returns the ID of the room they arrive in, or ErrNoExit if the room
// has no exit that way.
func (s *State) Move(player *Player, direction string) (string, error) {
	return s.Players.move(player, s.World.Locations, direction)
}

// move is Move for the registry: it reads and changes the room of
// player under r.mu, so it never races with Look or NamesIn, and tells
// both rooms under the same lock.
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
	r.sendRoomLocked(player.room, player, roomLeaveEvent(player.Name))
	player.room = destination
	r.sendRoomLocked(destination, player, roomEnterEvent(player.Name))
	return destination, nil
}
