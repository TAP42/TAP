package tcp

import (
	"errors"
	"fmt"
	"strings"

	"github.com/TAP42/TAP/game"
)

// handleMove moves the player through the exit named in args and
// replies with the room they arrive in, or NO_EXIT if there is none.
func handleMove(sess *session, args string, state *game.State) error {
	direction := strings.ToLower(strings.TrimSpace(args))
	room, err := state.Move(sess.player, direction)
	if errors.Is(err, game.ErrNoExit) {
		return writeLine(sess.conn, noExit)
	}
	if err != nil {
		return fmt.Errorf("move player: %w", err)
	}
	return writeLine(sess.conn, movedPrefix+room)
}
