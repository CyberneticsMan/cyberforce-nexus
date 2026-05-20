package ws

import (
	"log"
	"net/url"
	"time"

	gorilla "github.com/gorilla/websocket"
)

// Simple WebSocket client. Connects to server and exposes Send/Receive channels.

type ClientConn struct {
	Conn *gorilla.Conn
	Send chan []byte
	Recv chan []byte
	done chan struct{}
}

// Connect dials the websocket server at the given url (e.g. ws://localhost:8080/ws)
func Connect(rawurl string) (*ClientConn, error) {
	u, err := url.Parse(rawurl)
	if err != nil {
		return nil, err
	}
	c, _, err := gorilla.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		return nil, err
	}
	cc := &ClientConn{Conn: c, Send: make(chan []byte, 32), Recv: make(chan []byte, 32), done: make(chan struct{})}
	go cc.readLoop()
	go cc.writeLoop()
	return cc, nil
}

func (c *ClientConn) readLoop() {
	defer close(c.Recv)
	for {
		_, msg, err := c.Conn.ReadMessage()
		if err != nil {
			log.Printf("ws client read error: %v", err)
			return
		}
		select {
		case c.Recv <- msg:
		case <-c.done:
			return
		}
	}
}

func (c *ClientConn) writeLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()
	for {
		select {
		case msg, ok := <-c.Send:
			if !ok {
				// channel closed
				return
			}
			if err := c.Conn.WriteMessage(gorilla.TextMessage, msg); err != nil {
				log.Printf("ws client write error: %v", err)
				return
			}
		case <-ticker.C:
			// ping periodically
			_ = c.Conn.WriteMessage(gorilla.PingMessage, nil)
		case <-c.done:
			return
		}
	}
}

// Close shuts down the client connection.
func (c *ClientConn) Close() {
	close(c.done)
	c.Conn.Close()
}
