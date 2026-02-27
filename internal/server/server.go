package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/allataetm-svg/conzero/internal/agent"
	"github.com/allataetm-svg/conzero/internal/config"
)

type Server struct {
	cfg   *config.Config
	agent *agent.Agent
}

func New(cfg *config.Config, agt *agent.Agent) *Server {
	return &Server{cfg: cfg, agent: agt}
}

func (s *Server) Start() {
	http.HandleFunc("/health", s.healthHandler)
	http.HandleFunc("/agent/run", s.runAgentHandler)
	http.HandleFunc("/agent/status/", s.statusHandler)

	addr := fmt.Sprintf("%s:%d", s.cfg.Server.Host, s.cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func (s *Server) healthHandler(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{
		"status": "ok",
		"agent":  s.agent.Name(),
	})
}

func (s *Server) runAgentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req struct {
		TaskID string `json:"task_id"`
		Prompt string `json:"prompt"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result, err := s.agent.RunTask(req.TaskID, req.Prompt)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{
		"task_id": req.TaskID,
		"result":  result,
	})
}

func (s *Server) statusHandler(w http.ResponseWriter, r *http.Request) {
	taskID := r.URL.Path[len("/agent/status/"):]
	task, ok := s.agent.GetTaskStatus(taskID)

	if !ok {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	json.NewEncoder(w).Encode(task)
}
