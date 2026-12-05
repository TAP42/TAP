package game

// ChatRoom sends message from player to everyone else in their room.
func (s *State) ChatRoom(player *Player, message string) {
	s.Players.chatRoom(player, message)
}

// ChatGlobal sends message from player to every other connected player.
func (s *State) ChatGlobal(player *Player, message string) {
	s.Players.chatGlobal(player, message)
}

// chatRoom reads the room of player and sends to it under one lock, so
// a player moving at the same time is either fully in or fully out.
func (r *Registry) chatRoom(player *Player, message string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	line := roomChatEvent(player.Name, message)
	r.sendRoomLocked(player.room, player, line)
}

// chatGlobal sends message from player to everyone else, under r.mu.
func (r *Registry) chatGlobal(player *Player, message string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.sendAllLocked(player, globalChatEvent(player.Name, message))
}
