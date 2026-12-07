package tcp

import "github.com/TAP42/TAP/game"

// handleCommand answers one command and reports whether the client leaves.
func handleCommand(
	sess *session,
	command string,
	args string,
	state *game.State,
) (bool, error) {
	switch command {
	case "QUIT":
		sess.reply(byeReply)
		return true, nil
	case "CONNECT":
		handleConnect(sess, args, state)
		return false, nil
	}
	if sess.player == nil {
		sess.reply(noConnected)
		return false, nil
	}
	return false, handlePlayerCommand(sess, command, args, state)
}

// handlePlayerCommand answers a command that needs a connected player.
func handlePlayerCommand(
	sess *session,
	command string,
	args string,
	state *game.State,
) error {
	switch command {
	case "LOOK":
		return handleLook(sess, state)
	case "MOVE":
		return handleMove(sess, args, state)
	case "CHAT":
		handleChat(sess, args, state)
		return nil
	case "GROUP":
		return handleGroup(sess, args, state)
	case "WHO":
		handleWho(sess, state)
		return nil
	default:
		sess.reply(unknownCommand)
		return nil
	}
}
