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

import "sync"

// EventBroker manages subscriptions for all jobs.
//
// One job can have multiple connected clients.
//
// Example:
//
// Job-123
//    ├── Client A
//    ├── Client B
//
// Job-456
//    ├── Client C
type EventBroker struct {
	// Protects the subscribers map from concurrent access.
	mu sync.RWMutex

	// Maps a Job ID to all clients listening for updates on that job.
	//
	// Key:
	//   jobID
	//
	// Value:
	//   Slice of channels, one channel per connected client.
	subscribers map[string][]chan Event
}

// NewEventBroker creates and initializes an EventBroker.
func NewEventBroker() *EventBroker {
	return &EventBroker{
		subscribers: make(map[string][]chan Event),
	}
}

// Subscribe registers a new client for a job.
//
// It creates a dedicated channel for the client, stores it in the broker,
// and returns the channel to the caller.
//
// The HTTP handler will later wait on this channel for new events.
func (b *EventBroker) Subscribe(jobID string) chan Event {
	// Create a dedicated channel for this client.
	ch := make(chan Event)

	b.mu.Lock()
	defer b.mu.Unlock()

	b.subscribers[jobID] = append(
		b.subscribers[jobID],
		ch,
	)

	return ch
}

// Publish sends an event to every client currently subscribed to a job.
//
// Every connected browser has its own channel.
// Sending to each channel wakes up its corresponding HTTP handler,
// which then streams the event to the browser.
func (b *EventBroker) Publish(jobID string, event Event) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	for _, ch := range b.subscribers[jobID] {
		ch <- event
	}
}

// Unsubscribe removes a client from a job.
//
// This should be called whenever a browser disconnects.
//
// It also closes the client's channel and removes the job entry
// entirely if there are no more subscribers.
func (b *EventBroker) Unsubscribe(jobID string, target chan Event) {
	b.mu.Lock()
	defer b.mu.Unlock()

	subs := b.subscribers[jobID]

	for i, ch := range subs {
		if ch == target {
			// Remove this channel from the slice.
			b.subscribers[jobID] = append(
				subs[:i],
				subs[i+1:]...,
			)

			// Close the channel so any goroutines waiting on it
			// know that no more events will arrive.
			close(ch)

			break
		}
	}

	// Remove the job entirely if nobody is listening anymore.
	if len(b.subscribers[jobID]) == 0 {
		delete(b.subscribers, jobID)
	}
}