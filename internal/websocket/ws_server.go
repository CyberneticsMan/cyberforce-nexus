package websocket

import (
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func wsHandler(w http.ResponseWriter, r *http.Request) {

	// upgrade HTTP connection → WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Upgrade error:", err)
		return
	}

	defer conn.Close()

	for {
		// read message
		messageType, message, err := conn.ReadMessage()
		if err != nil {
			// if the client closed the connection cleanly, report and stop
			if websocket.IsCloseError(err, websocket.CloseNormalClosure) {
				fmt.Println("Client closed connection")
			} else {
				fmt.Println("Read error:", err)
			}
			break
		}

		fmt.Println("Received:", string(message))

		// echo back
		err = conn.WriteMessage(messageType, message)
		if err != nil {
			fmt.Println("Write error:", err)
			break
		}
	}
}

func StartServer(addr, path string) error {
	// use the provided path and address
	http.HandleFunc(path, wsHandler)

	fmt.Printf("Server running on %s\n", addr)
	return http.ListenAndServe(addr, nil)
}
