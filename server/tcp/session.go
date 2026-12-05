package tcp

import (
	"bufio"
	"errors"
	"io"
	"log"
	"net"

	"github.com/TAP42/TAP/game"
)

// outboxSize is how many lines a client can have waiting to be sent.
const outboxSize = 32

// session is the state of one TCP connection.
type session struct {
	outbox chan string  // lines waiting for writeLoop
	player *game.Player // nil until CONNECT succeeds
}

// handleConnection greets one client, then answers its commands until it
// quits or disconnects.
func handleConnection(conn net.Conn, state *game.State) {
	sess := &session{outbox: make(chan string, outboxSize)}
	go writeLoop(conn, sess.outbox)
	// Deferred calls run in reverse: the player leaves the registry
	// before the outbox closes, so nothing is ever sent to a closed one.
	defer close(sess.outbox)
	defer sess.leave(state.Players)

	sess.reply(greeting)
	reader := bufio.NewReader(conn)
	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			logReadEnd(conn, err)
			return
		}
		command, args := parseCommand(message)
		quit, err := handleCommand(sess, command, args, state)
		if err != nil {
			log.Printf("handle %s: %v", command, err)
			return
		}
		if quit {
			return
		}
	}
}

// reply queues line for the client; writeLoop sends it.
func (sess *session) reply(line string) {
	sess.outbox <- line
}

// leave frees the session's player name, if it has one.
func (sess *session) leave(players *game.Registry) {
	if sess.player != nil {
		players.Remove(sess.player.Name)
	}
}

// logReadEnd logs why the client stopped sending: a clean disconnect
// (EOF) or a real network error.
func logReadEnd(conn net.Conn, err error) {
	if errors.Is(err, io.EOF) {
		log.Printf("%s disconnected", conn.RemoteAddr())
		return
	}
	log.Printf("read from %s: %v", conn.RemoteAddr(), err)
}
