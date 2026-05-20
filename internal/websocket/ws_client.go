package websocket

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/url"
	"os/exec"
	"sync"
	"syscall"
	"time"

	"github.com/gorilla/websocket"

	"cyberforce-nexus/pkg/protocol"
)

func StartClient(ctx context.Context, controllerURL, agentID string, outbound chan protocol.Message) {
	if controllerURL == "" {
		controllerURL = "ws://localhost:9090/ws"
	}

	u, err := url.Parse(controllerURL)
	if err != nil || u.Scheme == "" || u.Host == "" {
		log.Printf("invalid controller URL %q: %v", controllerURL, err)
		return
	}

	backoff := time.Second
	for {
		if ctx.Err() != nil {
			return
		}

		conn, _, err := websocket.DefaultDialer.Dial(u.String(), nil)
		if err != nil {
			log.Printf("dial error: %v", err)
			if !sleepWithContext(ctx, backoff) {
				return
			}
			if backoff < 10*time.Second {
				backoff *= 2
			}
			continue
		}

		log.Printf("agent %s connected to controller %s", agentID, controllerURL)
		backoff = time.Second

		connCtx, cancel := context.WithCancel(ctx)
		var wg sync.WaitGroup
		var closeOnce sync.Once
		closeConn := func() {
			closeOnce.Do(func() {
				cancel()
				_ = conn.Close()
			})
		}

		wg.Add(2)
		go func() {
			defer wg.Done()
			defer closeConn()
			for {
				select {
				case <-connCtx.Done():
					return
				case msg := <-outbound:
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
				}
			}
		}()

		go func() {
			defer wg.Done()
			defer closeConn()
			for {
				if err := readAndHandleMessage(connCtx, conn, agentID, outbound); err != nil {
					if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) || connCtx.Err() != nil {
						return
					}
					log.Printf("read error: %v", err)
					return
				}
			}
		}()

		wg.Wait()
		fmt.Println("connection closed, reconnecting...")
	}
}

func readAndHandleMessage(ctx context.Context, conn *websocket.Conn, agentID string, outbound chan protocol.Message) error {
	_, message, err := conn.ReadMessage()
	if err != nil {
		return err
	}

	var msg protocol.Message
	if err := json.Unmarshal(message, &msg); err != nil {
		return err
	}

	switch msg.Type {
	case protocol.MessageTask:
		return handleTaskMessage(ctx, agentID, msg, outbound)
	case protocol.MessageHeartbeat:
		log.Printf("heartbeat from controller for agent %s", agentID)
	case protocol.MessageTaskResult:
		log.Printf("controller sent task result request for agent %s", agentID)
	default:
		log.Printf("received %s from controller", msg.Type)
	}

	return nil
}

func handleTaskMessage(ctx context.Context, agentID string, msg protocol.Message, outbound chan protocol.Message) error {
	var payload protocol.TaskPayload
	if err := decodePayload(msg.Payload, &payload); err != nil {
		return err
	}

	log.Printf("agent %s received task %s: %s", agentID, payload.TaskID, payload.Command)

	stdout, stderr, exitCode, execErr := executeTask(ctx, payload.Command)
	status := "completed"
	if execErr != nil {
		status = "failed"
	}

	result := protocol.NewTaskResultMessage(agentID, payload.TaskID, status, exitCode, stdout, stderr, execErrString(execErr))
	if !sendProtocolMessage(ctx, outbound, result) {
		return context.Canceled
	}

	return nil
}

func executeTask(ctx context.Context, command string) (string, string, int, error) {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	exitCode := 0
	if err != nil {
		exitCode = 1
		if exitErr, ok := err.(*exec.ExitError); ok {
			if status, ok := exitErr.Sys().(syscall.WaitStatus); ok {
				exitCode = status.ExitStatus()
			}
		}
	}

	return stdout.String(), stderr.String(), exitCode, err
}

func decodePayload(src any, dst any) error {
	data, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dst)
}

func sendProtocolMessage(ctx context.Context, outbound chan protocol.Message, msg protocol.Message) bool {
	select {
	case outbound <- msg:
		return true
	case <-ctx.Done():
		return false
	}
}

func sleepWithContext(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}

func execErrString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}
