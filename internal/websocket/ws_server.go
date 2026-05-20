package websocket

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"cyberforce-nexus/pkg/protocol"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

type connectedAgent struct {
	conn *websocket.Conn
	mu   sync.Mutex
}

func (a *connectedAgent) writeJSON(v any) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.conn.WriteJSON(v)
}

var (
	agentsMu sync.RWMutex
	agents   = make(map[string]*connectedAgent)
)

func registerAgent(agentID string, conn *websocket.Conn) {
	if agentID == "" {
		return
	}

	agentsMu.Lock()
	defer agentsMu.Unlock()
	agents[agentID] = &connectedAgent{conn: conn}
}

func unregisterAgent(agentID string, conn *websocket.Conn) {
	if agentID == "" {
		return
	}

	agentsMu.Lock()
	defer agentsMu.Unlock()
	if current, ok := agents[agentID]; ok && current.conn == conn {
		delete(agents, agentID)
	}
}

func getAgent(agentID string) (*connectedAgent, bool) {
	agentsMu.RLock()
	defer agentsMu.RUnlock()
	agent, ok := agents[agentID]
	return agent, ok
}

func wsHandler(w http.ResponseWriter, r *http.Request) {

	// upgrade HTTP connection → WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Upgrade error:", err)
		return
	}

	defer conn.Close()
	var agentID string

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

		if msg.AgentID != "" {
			agentID = msg.AgentID
			registerAgent(agentID, conn)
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
		case protocol.MessageTaskResult:
			payloadBytes, err := json.Marshal(msg.Payload)
			if err != nil {
				fmt.Println("Task result payload marshal error:", err)
				continue
			}

			var payload protocol.TaskResultPayload
			if err := json.Unmarshal(payloadBytes, &payload); err != nil {
				fmt.Println("Task result payload decode error:", err)
				continue
			}

			fmt.Printf("Task result from %s task=%s status=%s exit=%d\n", msg.AgentID, payload.TaskID, payload.Status, payload.ExitCode)
			if payload.Stdout != "" {
				fmt.Printf("stdout: %s\n", payload.Stdout)
			}
			if payload.Stderr != "" {
				fmt.Printf("stderr: %s\n", payload.Stderr)
			}
			if payload.Error != "" {
				fmt.Printf("error: %s\n", payload.Error)
			}
		default:
			fmt.Printf("Received %s from %s\n", msg.Type, msg.AgentID)
		}
	}

	if agentID != "" {
		unregisterAgent(agentID, conn)
	}
}

func StartServer(addr, path string) error {
	mux := http.NewServeMux()
	mux.HandleFunc(path, wsHandler)
	mux.HandleFunc("/tasks", taskHandler)

	fmt.Printf("Server running on %s\n", addr)
	return http.ListenAndServe(addr, mux)
}

type taskRequest struct {
	AgentID string `json:"agent_id"`
	TaskID  string `json:"task_id,omitempty"`
	Command string `json:"command"`
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req taskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json body", http.StatusBadRequest)
		return
	}
	if req.AgentID == "" || req.Command == "" {
		http.Error(w, "agent_id and command are required", http.StatusBadRequest)
		return
	}
	if req.TaskID == "" {
		req.TaskID = fmt.Sprintf("task-%d", time.Now().UnixNano())
	}

	agent, ok := getAgent(req.AgentID)
	if !ok {
		http.Error(w, "agent not connected", http.StatusNotFound)
		return
	}

	msg := protocol.NewTaskMessage(req.AgentID, req.TaskID, req.Command)
	if err := agent.writeJSON(msg); err != nil {
		unregisterAgent(req.AgentID, agent.conn)
		http.Error(w, "failed to dispatch task", http.StatusBadGateway)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(msg)
}
