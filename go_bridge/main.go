package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type PlatformEvent struct {
	MessageID string  `json:"messageId"`
	UserID    string  `json:"userId"`
	GroupID   string  `json:"groupId,omitempty"`
	Nickname  string  `json:"nickname,omitempty"`
	GroupName string  `json:"groupName,omitempty"`
	Text      string  `json:"text"`
	Timestamp float64 `json:"timestamp,omitempty"`
}

type TargetPayload struct {
	GroupID string `json:"groupId,omitempty"`
	UserID  string `json:"userId,omitempty"`
}

type ContentPayload struct {
	Type string `json:"type,omitempty"`
	Text string `json:"text,omitempty"`
}

type SourcePayload struct {
	MessageID string `json:"messageId,omitempty"`
}

type SendRequest struct {
	Platform string         `json:"platform,omitempty"`
	Target   *TargetPayload `json:"target,omitempty"`
	Content  *ContentPayload `json:"content,omitempty"`
	Source   *SourcePayload `json:"source,omitempty"`
}

type eventQueue struct {
	mu     sync.Mutex
	events []PlatformEvent
}

func (q *eventQueue) push(evt PlatformEvent) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.events = append(q.events, evt)
}

func (q *eventQueue) popBatch(max int) []PlatformEvent {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.events) == 0 {
		return nil
	}
	if max <= 0 {
		max = 1
	}
	if max > len(q.events) {
		max = len(q.events)
	}
	out := make([]PlatformEvent, max)
	copy(out, q.events[:max])
	q.events = q.events[max:]
	return out
}

func (q *eventQueue) size() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.events)
}

func main() {
	queue := &eventQueue{events: make([]PlatformEvent, 0)}

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{"status": "ok"})
	})

	http.HandleFunc("/bot-info", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]any{
			"botId":    "go-bot",
			"botName":  "Go Bridge Bot",
			"platform": "go",
		})
	})

	http.HandleFunc("/ingest", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var evt PlatformEvent
		if err := json.NewDecoder(r.Body).Decode(&evt); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}
		if evt.Timestamp == 0 {
			evt.Timestamp = float64(time.Now().UnixMilli()) / 1000.0
		}
		queue.push(evt)
		writeJSON(w, map[string]any{"ok": true, "queued": queue.size()})
	})

	http.HandleFunc("/poll", func(w http.ResponseWriter, r *http.Request) {
		timeoutMs := parseIntQuery(r, "timeoutMs", 1000)
		max := parseIntQuery(r, "max", 20)

		deadline := time.Now().Add(time.Duration(timeoutMs) * time.Millisecond)
		for queue.size() == 0 && time.Now().Before(deadline) {
			time.Sleep(100 * time.Millisecond)
		}

		events := queue.popBatch(max)
		if events == nil {
			events = make([]PlatformEvent, 0)
		}
		writeJSON(w, map[string]any{"events": events})
	})

	http.HandleFunc("/send", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		var req SendRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			writeJSON(w, map[string]any{"ok": false, "error": err.Error()})
			return
		}

		log.Printf("Outbound message => %+v", req)
		writeJSON(w, map[string]any{"ok": true})
	})

	addr := ":18084"
	log.Printf("go_bridge listening on %s", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

func parseIntQuery(r *http.Request, key string, fallback int) int {
	value := r.URL.Query().Get(key)
	if value == "" {
		return fallback
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	if n < 1 {
		return 1
	}
	if key == "max" && n > 200 {
		return 200
	}
	return n
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(payload)
}
