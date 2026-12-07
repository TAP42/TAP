package tcp

import (
	"errors"
	"fmt"
	"strings"

	"github.com/TAP42/TAP/game"
)

// handleGroup answers "GROUP <action> [name]".
func handleGroup(sess *session, args string, state *game.State) error {
	action, _, _ := strings.Cut(strings.TrimSpace(args), " ")
	switch strings.ToUpper(action) {
	case "CREATE":
		return handleGroupCreate(sess, state)
	case "LEAVE":
		return handleGroupLeave(sess, state)
	default:
		sess.reply(unknownGroupAction)
		return nil
	}
}

// handleGroupCreate makes the player lead a new group.
func handleGroupCreate(sess *session, state *game.State) error {
	id, err := state.CreateGroup(sess.player)
	if errors.Is(err, game.ErrAlreadyInGroup) {
		sess.reply(alreadyInGroup)
		return nil
	}
	if err != nil {
		return fmt.Errorf("create group: %w", err)
	}
	sess.reply(groupPrefix + id)
	return nil
}

// handleGroupLeave takes the player out of their group.
func handleGroupLeave(sess *session, state *game.State) error {
	err := state.LeaveGroup(sess.player)
	if errors.Is(err, game.ErrNotInGroup) {
		sess.reply(notInGroup)
		return nil
	}
	if err != nil {
		return fmt.Errorf("leave group: %w", err)
	}
	sess.reply(okReply)
	return nil
}
