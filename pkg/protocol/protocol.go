package protocol

import "time"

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

func NewMetricsMessage(agentID string, cpuUsage, ramUsage float64) Message {
	return Message{
		Type:      MessageMetrics,
		AgentID:   agentID,
		Timestamp: time.Now().Unix(),
		Payload: MetricsPayload{
			CPUUsage: cpuUsage,
			RAMUsage: ramUsage,
		},
	}
}

func NewHeartbeatMessage(agentID, status string) Message {
	return Message{
		Type:      MessageHeartbeat,
		AgentID:   agentID,
		Timestamp: time.Now().Unix(),
		Payload: HeartbeatPayload{
			Status: status,
		},
	}
}
