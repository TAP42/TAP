package tcp

import (
	"strconv"

	"github.com/TAP42/TAP/game"
)

// handleWho replies with how many players are connected.
func handleWho(sess *session, state *game.State) {
	sess.reply(playersPrefix + strconv.Itoa(state.Players.Count()))
}
