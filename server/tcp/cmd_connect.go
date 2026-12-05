package tcp

import (
	"strings"

	"github.com/TAP42/TAP/game"
)

// handleConnect gives the session a player name, once, if the name is free.
func handleConnect(sess *session, name string, state *game.State) {
	if sess.player != nil {
		sess.reply(alreadyConnected)
		return
	}
	if name == "" || strings.ContainsAny(name, " \t") {
		sess.reply(invalidName)
		return
	}
	player, err := state.Players.Add(name, sess.outbox)
	if err != nil {
		sess.reply(nameInUse)
		return
	}
	sess.player = player
	sess.reply(connectedReply)
}
