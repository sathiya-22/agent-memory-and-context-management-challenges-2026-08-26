package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/google/uuid"
)

// ContextEntry represents a single piece of agent memory or context.
type ContextEntry struct {
	ID           string    `json:"id"`
	AgentID      string    `json:"agent_id"`
	InteractionID string    `json:"interaction_id"` // e.g., session ID, task ID
	ContextType  string    `json:"context_type"`   // e.g., "conversation", "tool_memory", "scratchpad"
	ToolName     string    `json:"tool_name,omitempty"` // Relevant if ContextType is "tool_memory"
	Data         string    `json:"data"`           // The actual memory content
	Timestamp    time.Time `json:"timestamp"`
}

// ContextStore is a simple in-memory store for demonstration.
// In a production system, this would be backed by a database (e.g., PostgreSQL, Redis, S3).
type ContextStore struct {
	mu      sync.RWMutex
	entries map[string]ContextEntry // ID -> ContextEntry
	// For easier querying, we might also have indices:
	// agentID -> []ID
	// agentID_interactionID -> []ID
}

func NewContextStore() *ContextStore {
	return &ContextStore{
		entries: make(map[string]ContextEntry),
	}
}

// AddContext stores a new context entry.
func (s *ContextStore) AddContext(entry ContextEntry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry.ID = uuid.New().String()
	entry.Timestamp = time.Now().UTC()
	s.entries[entry.ID] = entry
	log.Printf("Stored context for AgentID: %s, InteractionID: %s, Type: %s, ID: %s",
		entry.AgentID, entry.InteractionID, entry.ContextType, entry.ID)
}

// GetContext retrieves context entries based on provided filters.
func (s *ContextStore) GetContext(agentID, interactionID, contextType, toolName string) []ContextEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var results []ContextEntry
	for _, entry := range s.entries {
		match := true
		if agentID != "" && entry.AgentID != agentID {
			match = false
		}
		if interactionID != "" && entry.InteractionID != interactionID {
			match = false
		}
		if contextType != "" && entry.ContextType != contextType {
			match = false
		}
		if toolName != "" && entry.ToolName != toolName {
			match = false
		}

		if match {
			results = append(results, entry)
		}
	}
	// In a real system, you might want to sort by timestamp or add pagination
	return results
}

var store *ContextStore

func main() {
	store = NewContextStore()

	http.HandleFunc("/context", contextHandler)

	log.Println("Agent Context Manager service starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func contextHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	switch r.Method {
	case http.MethodPost:
		addContext(w, r)
	case http.MethodGet:
		getContext(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func addContext(w http.ResponseWriter, r *http.Request) {
	var entry ContextEntry
	if err := json.NewDecoder(r.Body).Decode(&entry); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if entry.AgentID == "" || entry.Data == "" || entry.ContextType == "" {
		http.Error(w, "AgentID, ContextType, and Data are required", http.StatusBadRequest)
		return
	}

	store.AddContext(entry)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(entry) // Return the stored entry with its generated ID and timestamp
}

func getContext(w http.ResponseWriter, r *http.Request) {
	agentID := r.URL.Query().Get("agent_id")
	interactionID := r.URL.Query().Get("interaction_id")
	contextType := r.URL.Query().Get("context_type")
	toolName := r.URL.Query().Get("tool_name")

	results := store.GetContext(agentID, interactionID, contextType, toolName)
	json.NewEncoder(w).Encode(results)
}
