package gameserver

import (
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

const (
	sendQueueSize  = 256  // messages, so that a busy machine or a short hiccup does not cost anybody their connection
	maxMessageSize = 4096 // the biggest command is a battleship fleet, a few hundred bytes
)

// close codes sent to the browser, 4000-4999 is the range reserved for applications.
// The client reconnects on everything except these (see web/api.js)
const (
	CloseReplaced = 4001 // the same player connected from somewhere else
	CloseRoomGone = 4002 // the room is over and was removed, or the player left it
	CloseNoRoom   = 4004 // there is no such room or the player is not in it
)

// client owns one websocket connection. The room only ever puts messages in the queue, a separate goroutine writes them,
// so a slow connection cannot hold up the room
type client struct {
	conn *websocket.Conn
	send chan []byte

	once   sync.Once
	closed chan struct{}
	code   int
	reason string
}

func newClient(conn *websocket.Conn) *client {
	return &client{
		conn:   conn,
		send:   make(chan []byte, sendQueueSize),
		closed: make(chan struct{}),
	}
}

// queue hands a message to the writer. A client that is too far behind is dropped, it gets the current state when it reconnects
func (c *client) queue(message any) {
	data, err := json.Marshal(message)
	if err != nil {
		log.Printf("cannot encode message: %v", err)
		return
	}

	select {
	case <-c.closed:
	case c.send <- data:
	default:
		c.close(websocket.CloseTryAgainLater, "too slow")
	}
}

// close can be called from any goroutine and more than once, the first call decides the close code
func (c *client) close(code int, reason string) {
	c.once.Do(func() {
		c.code, c.reason = code, reason
		close(c.closed)
	})
}

func (c *client) writeLoop(writeWait, pingEvery time.Duration) {
	ping := time.NewTicker(pingEvery)
	defer func() {
		ping.Stop()
		c.close(websocket.CloseGoingAway, "")
		c.conn.Close()
	}()

	for {
		select {
		case data := <-c.send:
			c.conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.conn.WriteMessage(websocket.TextMessage, data); err != nil {
				return
			}
		case <-ping.C:
			if err := c.conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(writeWait)); err != nil {
				return
			}
		case <-c.closed:
			message := websocket.FormatCloseMessage(c.code, c.reason)
			c.conn.WriteControl(websocket.CloseMessage, message, time.Now().Add(writeWait))
			return
		}
	}
}

// readLoop forwards commands to the room until the connection ends. A connection that stops answering pings ends too
func (c *client) readLoop(room *Room, playerID PlayerID, pongWait time.Duration) {
	defer func() {
		c.close(websocket.CloseNormalClosure, "")
		room.post(disconnectEvent{playerID: playerID, client: c})
	}()

	c.conn.SetReadLimit(maxMessageSize)
	c.conn.SetReadDeadline(time.Now().Add(pongWait))
	c.conn.SetPongHandler(func(string) error {
		return c.conn.SetReadDeadline(time.Now().Add(pongWait))
	})

	for {
		_, data, err := c.conn.ReadMessage()
		if err != nil {
			return
		}

		var cmd Command
		if err := json.Unmarshal(data, &cmd); err != nil {
			c.queue(ClientView{Type: "error", View: "that is not a command"})
			continue
		}

		if !room.post(commandEvent{playerID: playerID, client: c, command: cmd}) {
			return
		}
	}
}
