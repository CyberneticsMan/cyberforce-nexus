package websocket

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gorilla/websocket"

	"cyberforce-nexus/pkg/protocol"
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
		_, message, err := conn.ReadMessage()
		if err != nil {
			// if the client closed the connection cleanly, report and stop
			if websocket.IsCloseError(err, websocket.CloseNormalClosure) {
				fmt.Println("Client closed connection")
			} else {
				fmt.Println("Read error:", err)
			}
			break
		}

		var msg protocol.Message
		if err := json.Unmarshal(message, &msg); err != nil {
			fmt.Println("Invalid message:", err)
			continue
		}

		switch msg.Type {
		case protocol.MessageMetrics:
			payloadBytes, err := json.Marshal(msg.Payload)
			if err != nil {
				fmt.Println("Metrics payload marshal error:", err)
				continue
			}

			var payload protocol.MetricsPayload
			if err := json.Unmarshal(payloadBytes, &payload); err != nil {
				fmt.Println("Metrics payload decode error:", err)
				continue
			}

			fmt.Printf("Metrics from %s at %d: cpu=%.2f%% ram=%.2f%%\n", msg.AgentID, msg.Timestamp, payload.CPUUsage, payload.RAMUsage)
		case protocol.MessageHeartbeat:
			fmt.Printf("Heartbeat from %s\n", msg.AgentID)
		default:
			fmt.Printf("Received %s from %s\n", msg.Type, msg.AgentID)
		}
	}
}

func StartServer(addr, path string) error {
	// use the provided path and address
	http.HandleFunc(path, wsHandler)

	fmt.Printf("Server running on %s\n", addr)
	return http.ListenAndServe(addr, nil)
}
