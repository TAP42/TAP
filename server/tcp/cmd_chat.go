package tcp

import (
	"strings"

	"github.com/TAP42/TAP/game"
)

// handleChat sends the message in args to its scope: "ROOM <message>"
// or "GLOBAL <message>". GROUP always fails until groups exist.
func handleChat(sess *session, args string, state *game.State) {
	scope, message, _ := strings.Cut(strings.TrimSpace(args), " ")
	scope = strings.ToUpper(scope)
	message = strings.TrimSpace(message)
	switch {
	case scope == "GROUP":
		sess.reply(notInGroup)
	case scope != "ROOM" && scope != "GLOBAL":
		sess.reply(invalidScope)
	case message == "":
		sess.reply(emptyMessage)
	case scope == "ROOM":
		state.ChatRoom(sess.player, message)
		sess.reply(okReply)
	default:
		state.ChatGlobal(sess.player, message)
		sess.reply(okReply)
	}
}
