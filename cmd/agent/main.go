package main

import (
	"log"
	"time"

	ws "cyberforce-nexus/internal/websocket"
)

func main() {
	// connect to controller websocket
	go func() {
		// retry loop
		url := "ws://localhost:8080/ws"
		for {
			c, err := ws.Connect(url)
			if err != nil {
				log.Printf("failed to connect to websocket: %v; retrying in 2s", err)
				time.Sleep(2 * time.Second)
				continue
			}
			log.Printf("connected to %s", url)

			// example: echo any received messages to stdout and send a ping message
			go func() {
				for msg := range c.Recv {
					log.Printf("received: %s", string(msg))
				}
			}()

			// send a hello message
			c.Send <- []byte("hello from agent")

			// block until connection closed
			<-c.Recv
			c.Close()
			log.Printf("disconnected; retrying in 2s")
			time.Sleep(2 * time.Second)
		}
	}()

	// keep main alive
	select {}
}
