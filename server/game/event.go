package game

import "strconv"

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

// roomEnterEvent is the line the others in a room get when name
// arrives in it (RFC 42TAP 6.2.1).
func roomEnterEvent(name string) string {
	return "EVT ROOM PRESENCE ENTER " + name
}

// roomLeaveEvent is the line the others in a room get when name
// leaves it (RFC 42TAP 6.2.1).
func roomLeaveEvent(name string) string {
	return "EVT ROOM PRESENCE LEAVE " + name
}

// statsEvent is the line players get when the number of connected
// players changes to count (RFC 42TAP 6.2.2).
func statsEvent(count int) string {
	return "EVT STATS players=" + strconv.Itoa(count)
}
