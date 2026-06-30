// Copyright 2026 smahajkt
// 
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
// 
//     http://www.apache.org/licenses/LICENSE-2.0
// 
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package internal

import (
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Handler holds all dependencies required by our HTTP endpoints.
type Handler struct {
	broker     *EventBroker
	jobManager *JobManager
}

// NewHandler creates a new Handler.
func NewHandler(broker *EventBroker, jobManager *JobManager) *Handler {
	return &Handler{
		broker:     broker,
		jobManager: jobManager,
	}
}

// StartJobHandler starts a new background job.
//
// Endpoint:
// POST /jobs?id=job-123
func (h *Handler) StartJobHandler(w http.ResponseWriter, r *http.Request) {

	jobID := r.URL.Query().Get("id")
	if jobID == "" {
		jobID = fmt.Sprintf("job-%d", time.Now().Unix())
	}

	h.jobManager.StartJob(jobID)

	w.Header().Set("Content-Type", "application/json")

	fmt.Fprintf(w, `{"jobId":"%s"}`, jobID)
}

// EventsHandler streams Server-Sent Events.
//
// Endpoint:
// GET /events/{jobId}
func (h *Handler) EventsHandler(w http.ResponseWriter, r *http.Request) {

	jobID := strings.TrimPrefix(r.URL.Path, "/events/")

	if jobID == "" {
		http.Error(w, "missing job id", http.StatusBadRequest)
		return
	}

	// Required SSE headers.
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	// Subscribe this client.
	client := h.broker.Subscribe(jobID)

	// Ensure cleanup when the client disconnects.
	defer h.broker.Unsubscribe(jobID, client)
	
	heartbeat := time.NewTicker(2 * time.Second)
	defer heartbeat.Stop()

	// Listen until the browser disconnects.
	for {
		select {

		case <-r.Context().Done():
			return

		case <-heartbeat.C:

			fmt.Fprintf(w, "event: heartbeat\n")
			fmt.Fprintf(w, "data: ping\n\n")
			fmt.Fprintf(w, ": keepalive\n\n")
			flusher.Flush()
	
			flusher.Flush()

		case event, ok := <-client:

			if !ok {
				return
			}

			fmt.Fprintf(w, "event: %s\n", event.Event)
			fmt.Fprintf(w, "data: %s\n\n", event.Data)

			flusher.Flush()
		}
	}
}