package controller

import (
	"bytes"
	"embed"
	"encoding/json"
	"html/template"
	"net/http"
	"time"

	ws "cyberforce-nexus/internal/websocket"
)

//go:embed dashboard.html tailwind-full.css tailwind.js
var dashboardFS embed.FS

var dashboardTemplate = template.Must(template.ParseFS(dashboardFS, "dashboard.html"))

type dashboardState struct {
	GeneratedAt     int64              `json:"generated_at"`
	ConnectedAgents int                `json:"connected_agents"`
	Agents          []ws.AgentSnapshot `json:"agents"`
}

type taskRequest struct {
	AgentID string `json:"agent_id"`
	TaskID  string `json:"task_id,omitempty"`
	Command string `json:"command"`
}

func DashboardPage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_ = dashboardTemplate.Execute(w, nil)
}

func StateHandler(w http.ResponseWriter, r *http.Request) {
	agents := ws.SnapshotAgents()
	connected := 0
	for _, agent := range agents {
		if agent.Connected {
			connected++
		}
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(dashboardState{
		GeneratedAt:     time.Now().Unix(),
		ConnectedAgents: connected,
		Agents:          agents,
	})
}

func TaskHandler(w http.ResponseWriter, r *http.Request) {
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

	msg, err := ws.DispatchTask(req.AgentID, req.TaskID, req.Command)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	_ = json.NewEncoder(w).Encode(msg)
}

func MetricsHistoryHandler(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		http.Error(w, "agent_id required", http.StatusBadRequest)
		return
	}
	times, metrics, ok := ws.GetAgentMetricsHistory(agentID)
	if !ok {
		http.Error(w, "agent not found", http.StatusNotFound)
		return
	}
	type mJSON struct {
		CPU float64 `json:"cpu_usage"`
		RAM float64 `json:"ram_usage"`
	}
	resp := struct {
		AgentID string  `json:"agent_id"`
		Times   []int64 `json:"times"`
		Metrics []mJSON `json:"metrics"`
	}{AgentID: agentID, Times: times}
	for _, m := range metrics {
		resp.Metrics = append(resp.Metrics, mJSON{CPU: m.CPUUsage, RAM: m.RAMUsage})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

func TaskHistoryHandler(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	if agentID == "" {
		http.Error(w, "agent_id required", http.StatusBadRequest)
		return
	}
	hist, ok := ws.GetAgentTaskHistory(agentID)
	if !ok {
		http.Error(w, "agent not found", http.StatusNotFound)
		return
	}
	type trJSON struct {
		TaskID   string `json:"task_id"`
		Status   string `json:"status"`
		ExitCode int    `json:"exit_code"`
		Stdout   string `json:"stdout"`
		Stderr   string `json:"stderr"`
		Error    string `json:"error,omitempty"`
	}
	out := make([]trJSON, 0, len(hist))
	for _, t := range hist {
		out = append(out, trJSON{TaskID: t.TaskID, Status: t.Status, ExitCode: t.ExitCode, Stdout: t.Stdout, Stderr: t.Stderr, Error: t.Error})
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(struct {
		AgentID string   `json:"agent_id"`
		History []trJSON `json:"history"`
	}{AgentID: agentID, History: out})
}

func RenderDashboard() string {
	var buf bytes.Buffer
	_ = dashboardTemplate.Execute(&buf, nil)
	return buf.String()
}

func StaticHandler(w http.ResponseWriter, r *http.Request) {
	filename := r.URL.Path[len("/static/"):]
	if filename == "tailwind.css" {
		w.Header().Set("Content-Type", "text/css")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		data, err := dashboardFS.ReadFile("tailwind-full.css")
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Write(data)
		return
	}
	if filename == "tailwind.js" {
		w.Header().Set("Content-Type", "application/javascript")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		data, err := dashboardFS.ReadFile("tailwind.js")
		if err != nil {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		w.Write(data)
		return
	}
	http.Error(w, "not found", http.StatusNotFound)
}
