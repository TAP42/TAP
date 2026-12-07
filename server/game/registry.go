package game

import (
	"sync"
)

// Registry holds every connected player, indexed by name.
type Registry struct {
	mu          sync.Mutex
	players     map[string]*Player
	nextGroupID int // last group number handed out
}

// startRoom is where every new player appears.
const startRoom = "start"

// newRegistry returns an empty registry ready to use.
func newRegistry() *Registry {
	return &Registry{players: make(map[string]*Player)}
}

// Add registers a new player under name, who receives their lines
// through outbox, or fails if the name is taken. The others in the
// start room are told the player arrived, and everyone else gets the
// new player count.
func (r *Registry) Add(name string, outbox chan<- string) (*Player, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, present := r.players[name]; present {
		return nil, ErrNameInUse
	}
	player := &Player{Name: name, room: startRoom, outbox: outbox}
	r.players[name] = player
	r.sendRoomLocked(startRoom, player, roomEnterEvent(name))
	r.sendAllLocked(player, statsEvent(len(r.players)))
	return player, nil
}

// Remove frees the name of a player who left, tells the others in
// their room and gives everyone the new player count.
func (r *Registry) Remove(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	player, present := r.players[name]
	if !present {
		return
	}
	delete(r.players, name)
	r.sendRoomLocked(player.room, nil, roomLeaveEvent(name))
	r.sendAllLocked(nil, statsEvent(len(r.players)))
}

// Count returns how many players are connected.
func (r *Registry) Count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.players)
}

// NamesIn returns the names of the players currently in room.
func (r *Registry) NamesIn(room string) []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.namesInLocked(room)
}

// namesInLocked is NamesIn for callers that already hold r.mu.
func (r *Registry) namesInLocked(room string) []string {
	names := []string{}
	for _, user := range r.players {
		if user.room == room {
			names = append(names, user.Name)
		}
	}
	return names
}
