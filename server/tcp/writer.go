package tcp

import (
	"log"
	"net"
)

// writeLoop is the only writer of conn: it sends every line queued in
// outbox, in order, then closes conn once outbox is closed. If a write
// fails it closes conn at once, so the read loop stops too, and keeps
// draining outbox so that senders never block on a dead client.
func writeLoop(conn net.Conn, outbox <-chan string) {
	open := true
	for line := range outbox {
		if !open {
			continue
		}
		if err := writeLine(conn, line); err != nil {
			log.Printf("write: %v", err)
			closeOrLog(conn, "connection")
			open = false
		}
	}
	if open {
		closeOrLog(conn, "connection")
	}
}
