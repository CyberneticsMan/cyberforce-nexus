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

	defer c.Close()

	c.WriteMessage(websocket.TextMessage, []byte("hello"))

	_, msg, _ := c.ReadMessage()

	log.Println("Received:", string(msg))
}
