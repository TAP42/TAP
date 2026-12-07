package tcp

import (
	"fmt"
	"net"
	"strings"
)

// Protocol lines sent by the server.
const (
	// Defined by RFC 42TAP.
	greeting       = "OK hello proto=1"
	byeReply       = "OK bye"
	okReply        = "OK"
	nameInUse      = "ERR 201 NAME_IN_USE"
	connectedReply = "OK connected"
	noExit         = "ERR 301 NO_EXIT"
	notInGroup     = "ERR 401 NOT_IN_GROUP"
	alreadyInGroup = "ERR 402 ALREADY_IN_GROUP"
	// movedPrefix starts a MOVE reply; the new room ID follows it.
	movedPrefix = "OK room="
	// playersPrefix starts a WHO reply; the player count follows it.
	playersPrefix = "OK players="
	// groupPrefix starts a GROUP CREATE or JOIN reply; the group ID
	// follows it.
	groupPrefix = "OK group="

	// Not in the RFC: unknown command, command before CONNECT,
	// CONNECT sent twice, a bad name, an unknown CHAT scope, an
	// empty CHAT message or an unknown GROUP action.
	unknownCommand     = "ERR 400 UNKNOWN_COMMAND"
	noConnected        = "ERR 400 NOT_CONNECTED"
	alreadyConnected   = "ERR 400 ALREADY_CONNECTED"
	invalidName        = "ERR 400 INVALID_NAME"
	invalidScope       = "ERR 400 INVALID_SCOPE"
	emptyMessage       = "ERR 400 EMPTY_MESSAGE"
	unknownGroupAction = "ERR 400 UNKNOWN_GROUP_ACTION"
)

// parseCommand splits a line into an upper-case command and its arguments.
func parseCommand(message string) (string, string) {
	command, args, _ := strings.Cut(strings.TrimSpace(message), " ")
	return strings.ToUpper(command), args
}

// writeLine sends one protocol line to the client.
func writeLine(conn net.Conn, line string) error {
	_, err := fmt.Fprintf(conn, "%s\n", line)
	return err
}
