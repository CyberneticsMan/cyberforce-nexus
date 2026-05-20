package websocket

import (
	"log"
	"net/url"

	"github.com/gorilla/websocket"
)

func StartClient() {

	u := url.URL{Scheme: "ws", Host: "localhost:8080", Path: "/ws"}

	c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
	if err != nil {
		log.Fatal(err)
	}

	// ensure connection is closed when we're done
	defer c.Close()

	// send a greeting
	if err := c.WriteMessage(websocket.TextMessage, []byte("hello")); err != nil {
		log.Println("Write error:", err)
		return
	}

	// read echo
	_, msg, err := c.ReadMessage()
	if err != nil {
		log.Println("Read error:", err)
		return
	}

	log.Println("Received:", string(msg))

	// send a proper close control message so the server sees a normal close
	if err := c.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "")); err != nil {
		log.Println("Write close error:", err)
		return
	}
}
