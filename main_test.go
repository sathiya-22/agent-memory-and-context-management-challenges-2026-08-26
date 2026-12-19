package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestContextStoreAddAndGet(t *testing.T) {
	store := NewContextStore()

	entry := ContextEntry{
		AgentID:       "agent-1",
		InteractionID: "session-1",
		ContextType:   "conversation",
		Data:          "Hello agent",
	}

	store.AddContext(entry)

	results := store.GetContext("agent-1", "session-1", "conversation", "")
	if len(results) != 1 {
		t.Fatalf("Expected 1 result, got %d", len(results))
	}

	if results[0].Data != "Hello agent" {
		t.Errorf("Expected data 'Hello agent', got '%s'", results[0].Data)
	}
	if results[0].ID == "" {
		t.Error("Expected ID to be generated")
	}
	if results[0].Timestamp.IsZero() {
		t.Error("Expected Timestamp to be set")
	}
}

func TestContextStoreFiltering(t *testing.T) {
	store := NewContextStore()

	store.AddContext(ContextEntry{
		AgentID:       "agent-a",
		InteractionID: "sess-1",
		ContextType:   "tool_memory",
		ToolName:      "calculator",
		Data:          "2+2=4",
	})
	store.AddContext(ContextEntry{
		AgentID:       "agent-a",
		InteractionID: "sess-2",
		ContextType:   "conversation",
		Data:          "hi",
	})
	store.AddContext(ContextEntry{
		AgentID:       "agent-b",
		InteractionID: "sess-1",
		ContextType:   "tool_memory",
		ToolName:      "calculator",
		Data:          "3*3=9",
	})

	// Filter by AgentID
	resAgent := store.GetContext("agent-a", "", "", "")
	if len(resAgent) != 2 {
		t.Errorf("Expected 2 entries for agent-a, got %d", len(resAgent))
	}

	// Filter by ToolName
	resTool := store.GetContext("", "", "tool_memory", "calculator")
	if len(resTool) != 2 {
		t.Errorf("Expected 2 calculator tool memories, got %d", len(resTool))
	}

	// Filter by specific agent + interaction + type + tool
	resSpecific := store.GetContext("agent-a", "sess-1", "tool_memory", "calculator")
	if len(resSpecific) != 1 {
		t.Errorf("Expected 1 specific entry, got %d", len(resSpecific))
	}
	if resSpecific[0].Data != "2+2=4" {
		t.Errorf("Unexpected data: %s", resSpecific[0].Data)
	}
}

func TestHTTPContextEndpoints(t *testing.T) {
	store = NewContextStore()

	ts := httptest.NewServer(http.HandlerFunc(contextHandler))
	defer ts.Close()

	// 1. Test POST /context with missing required fields
	badPayload := map[string]string{
		"agent_id": "test-agent",
		// missing data and context_type
	}
	badBody, _ := json.Marshal(badPayload)
	resp, err := http.Post(ts.URL+"/context", "application/json", bytes.NewBuffer(badBody))
	if err != nil {
		t.Fatalf("Failed to send POST request: %v", err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status 400 for bad payload, got %d", resp.StatusCode)
	}

	// 2. Test successful POST /context
	validEntry := ContextEntry{
		AgentID:       "http-agent",
		InteractionID: "http-sess",
		ContextType:   "scratchpad",
		Data:          "working memory item",
	}
	validBody, _ := json.Marshal(validEntry)
	resp, err = http.Post(ts.URL+"/context", "application/json", bytes.NewBuffer(validBody))
	if err != nil {
		t.Fatalf("Failed to send POST request: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201 Created, got %d", resp.StatusCode)
	}

	var created ContextEntry
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatalf("Failed to decode response: %v", err)
	}
	if created.ID == "" {
		t.Error("Expected created entry to have an assigned ID")
	}

	// 3. Test GET /context with query parameters
	getResp, err := http.Get(ts.URL + "/context?agent_id=http-agent&context_type=scratchpad")
	if err != nil {
		t.Fatalf("Failed to send GET request: %v", err)
	}
	defer getResp.Body.Close()

	if getResp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200 OK, got %d", getResp.StatusCode)
	}

	var fetched []ContextEntry
	if err := json.NewDecoder(getResp.Body).Decode(&fetched); err != nil {
		t.Fatalf("Failed to decode GET response: %v", err)
	}

	if len(fetched) != 1 {
		t.Fatalf("Expected 1 fetched entry, got %d", len(fetched))
	}
	if fetched[0].Data != "working memory item" {
		t.Errorf("Expected data 'working memory item', got '%s'", fetched[0].Data)
	}
}
