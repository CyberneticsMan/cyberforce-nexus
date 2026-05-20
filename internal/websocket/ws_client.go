package websocket

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"time"

	"github.com/gorilla/websocket"

	"cyberforce-nexus/pkg/protocol"
)

func StartClient(ctx context.Context, agentID string, inbound <-chan protocol.Message) {

	u := url.URL{Scheme: "ws", Host: "localhost:8080", Path: "/ws"}
	backoff := time.Second

	for {
		select {
		case <-ctx.Done():
			return
		default:
		}

		c, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
		if err != nil {
			log.Printf("dial error: %v", err)
			select {
			case <-time.After(backoff):
				if backoff < 10*time.Second {
					backoff *= 2
				}
				continue
			case <-ctx.Done():
				return
			}
		}

		log.Printf("agent %s connected to controller", agentID)
		backoff = time.Second

		done := make(chan struct{})
		go func(conn *websocket.Conn) {
			defer close(done)
			defer conn.Close()

			for {
				select {
				case msg := <-inbound:
					data, err := json.Marshal(msg)
					if err != nil {
						log.Printf("marshal error: %v", err)
						continue
					}
					if err := conn.WriteMessage(websocket.TextMessage, data); err != nil {
						log.Printf("write error: %v", err)
						return
					}
					log.Printf("sent %s for agent %s", msg.Type, agentID)
				case <-ctx.Done():
					return
				}
			}
		}(c)

		<-done
		fmt.Println("connection closed, reconnecting...")
	}
}
