package game

// groupLeaveEvent is the line the members of a group get when name
// leaves it (RFC 42TAP 6.2.3).
func groupLeaveEvent(name string) string {
	return "EVT GROUP LEAVE " + name
}
