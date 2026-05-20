package websocket

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"sort"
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

type agentState struct {
	mu             sync.Mutex
	conn           *websocket.Conn
	connected      bool
	connectedAt    int64
	lastSeen       int64
	lastHeartbeat  int64
	metrics        *protocol.MetricsPayload
	lastTaskResult *protocol.TaskResultPayload
	// history buffers
	metricsHistory []protocol.MetricsPayload
	metricsTimes   []int64
	taskHistory    []protocol.TaskResultPayload
}

type AgentSnapshot struct {
	AgentID        string                      `json:"agent_id"`
	Connected      bool                        `json:"connected"`
	ConnectedAt    int64                       `json:"connected_at"`
	LastSeen       int64                       `json:"last_seen"`
	LastHeartbeat  int64                       `json:"last_heartbeat"`
	Metrics        *protocol.MetricsPayload    `json:"metrics,omitempty"`
	LastTaskResult *protocol.TaskResultPayload `json:"last_task_result,omitempty"`
}

var (
	agentsMu sync.RWMutex
	agents   = make(map[string]*agentState)
)

func getOrCreateAgent(agentID string) *agentState {
	agentsMu.Lock()
	defer agentsMu.Unlock()

	state, ok := agents[agentID]
	if !ok {
		state = &agentState{}
		agents[agentID] = state
	}

	return state
}

func findAgent(agentID string) (*agentState, bool) {
	agentsMu.RLock()
	defer agentsMu.RUnlock()
	state, ok := agents[agentID]
	return state, ok
}

// GetAgentMetricsHistory returns the timestamp slice and metrics payloads for the given agent.
func GetAgentMetricsHistory(agentID string) ([]int64, []protocol.MetricsPayload, bool) {
	state, ok := findAgent(agentID)
	if !ok {
		return nil, nil, false
	}
	times, metrics := state.getMetricsHistory()
	return times, metrics, true
}

// GetAgentTaskHistory returns the recent task result history for the given agent.
func GetAgentTaskHistory(agentID string) ([]protocol.TaskResultPayload, bool) {
	state, ok := findAgent(agentID)
	if !ok {
		return nil, false
	}
	return state.getTaskHistory(), true
}

func (a *agentState) markConnected(conn *websocket.Conn) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now().Unix()
	if a.connectedAt == 0 {
		a.connectedAt = now
	}
	a.conn = conn
	a.connected = true
	a.lastSeen = now
}

func (a *agentState) markDisconnected() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.conn = nil
	a.connected = false
	a.lastSeen = time.Now().Unix()
}

func (a *agentState) touch() {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lastSeen = time.Now().Unix()
}

func (a *agentState) setHeartbeat() {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now().Unix()
	a.lastSeen = now
	a.lastHeartbeat = now
}

func (a *agentState) setMetrics(m protocol.MetricsPayload) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now().Unix()
	a.lastSeen = now
	copy := m
	a.metrics = &copy
	// append to history (keep last 120 samples)
	a.metricsHistory = append(a.metricsHistory, copy)
	a.metricsTimes = append(a.metricsTimes, now)
	if len(a.metricsHistory) > 120 {
		a.metricsHistory = a.metricsHistory[len(a.metricsHistory)-120:]
		a.metricsTimes = a.metricsTimes[len(a.metricsTimes)-120:]
	}
}

func (a *agentState) setTaskResult(r protocol.TaskResultPayload) {
	a.mu.Lock()
	defer a.mu.Unlock()
	now := time.Now().Unix()
	a.lastSeen = now
	copy := r
	a.lastTaskResult = &copy
	// append to task history (keep last 200 tasks)
	a.taskHistory = append(a.taskHistory, copy)
	if len(a.taskHistory) > 200 {
		a.taskHistory = a.taskHistory[len(a.taskHistory)-200:]
	}
}

func (a *agentState) getMetricsHistory() ([]int64, []protocol.MetricsPayload) {
	a.mu.Lock()
	defer a.mu.Unlock()
	times := make([]int64, len(a.metricsTimes))
	copy(times, a.metricsTimes)
	hist := make([]protocol.MetricsPayload, len(a.metricsHistory))
	copy(hist, a.metricsHistory)
	return times, hist
}

func (a *agentState) getTaskHistory() []protocol.TaskResultPayload {
	a.mu.Lock()
	defer a.mu.Unlock()
	hist := make([]protocol.TaskResultPayload, len(a.taskHistory))
	copy(hist, a.taskHistory)
	return hist
}

func (a *agentState) snapshot(agentID string) AgentSnapshot {
	a.mu.Lock()
	defer a.mu.Unlock()

	snap := AgentSnapshot{
		AgentID:       agentID,
		Connected:     a.connected,
		ConnectedAt:   a.connectedAt,
		LastSeen:      a.lastSeen,
		LastHeartbeat: a.lastHeartbeat,
	}
	if a.metrics != nil {
		metrics := *a.metrics
		snap.Metrics = &metrics
	}
	if a.lastTaskResult != nil {
		result := *a.lastTaskResult
		snap.LastTaskResult = &result
	}

	return snap
}

func SnapshotAgents() []AgentSnapshot {
	agentsMu.RLock()
	defer agentsMu.RUnlock()

	snapshots := make([]AgentSnapshot, 0, len(agents))
	for agentID, state := range agents {
		snapshots = append(snapshots, state.snapshot(agentID))
	}

	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].AgentID < snapshots[j].AgentID
	})

	return snapshots
}

func DispatchTask(agentID, taskID, command string) (protocol.Message, error) {
	state, ok := findAgent(agentID)
	if !ok {
		return protocol.Message{}, errors.New("agent not found")
	}

	if taskID == "" {
		taskID = fmt.Sprintf("task-%d", time.Now().UnixNano())
	}

	state.mu.Lock()
	conn := state.conn
	connected := state.connected
	state.mu.Unlock()

	if !connected || conn == nil {
		return protocol.Message{}, errors.New("agent not connected")
	}

	msg := protocol.NewTaskMessage(agentID, taskID, command)
	if err := conn.WriteJSON(msg); err != nil {
		state.markDisconnected()
		return protocol.Message{}, err
	}

	return msg, nil
}

func wsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		fmt.Println("Upgrade error:", err)
		return
	}

	defer conn.Close()
	var agentID string

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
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
			getOrCreateAgent(agentID).markConnected(conn)
		}
		if agentID == "" {
			continue
		}

		state := getOrCreateAgent(agentID)
		state.touch()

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

			state.setMetrics(payload)
			fmt.Printf("Metrics from %s at %d: cpu=%.2f%% ram=%.2f%%\n", msg.AgentID, msg.Timestamp, payload.CPUUsage, payload.RAMUsage)
		case protocol.MessageHeartbeat:
			state.setHeartbeat()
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

			state.setTaskResult(payload)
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
		if state, ok := findAgent(agentID); ok {
			state.markDisconnected()
		}
	}
}

func StartServer(addr, path string) error {
	mux := http.NewServeMux()
	mux.HandleFunc(path, wsHandler)

	fmt.Printf("Server running on %s\n", addr)
	return http.ListenAndServe(addr, mux)
}
