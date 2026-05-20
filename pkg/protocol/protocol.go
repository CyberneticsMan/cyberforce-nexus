package protocol

type MessageType string

const (
	MessageHeartbeat MessageType = "heartbeat"
	MessageMetrics   MessageType = "metrics"
	MessageTask      MessageType = "task"
)

type Message struct {
	Type      MessageType `json:"type"`
	AgentID   string      `json:"agent_id"`
	Timestamp int64       `json:"timestamp"`
	Payload   any         `json:"payload"`
}

type HeartbeatPayload struct {
	Status string `json:"status"`
}

type MetricsPayload struct {
	CPUUsage float64 `json:"cpu_usage"`
	RAMUsage float64 `json:"ram_usage"`
}

type TaskPayload struct {
	TaskID  string `json:"task_id"`
	Command string `json:"command"`
}
