package game

// roomChatEvent is the line the others in the room get when name says
// message (RFC 42TAP 6.2.1).
func roomChatEvent(name, message string) string {
	return "EVT ROOM CHAT " + name + " " + message
}

// globalChatEvent is the line every other player gets when name says
// message to the whole server (RFC 42TAP 6.2.2).
func globalChatEvent(name, message string) string {
	return "EVT GLOBAL CHAT " + name + " " + message
}
