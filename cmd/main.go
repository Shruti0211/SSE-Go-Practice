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

package main

import (
	"log"
	"net/http"

	"sse-practice/internal"
)

func main() {

	// Create shared application components.
	broker := internal.NewEventBroker()
	jobManager := internal.NewJobManager(broker)
	handler := internal.NewHandler(broker, jobManager)

	// API endpoints.
	http.HandleFunc("/jobs", handler.StartJobHandler)
	http.HandleFunc("/events/", handler.EventsHandler)

	// Serve static frontend.
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	log.Println("Server started on http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}