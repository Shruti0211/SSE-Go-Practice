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
	"time"
)

// JobManager is responsible for running background jobs.
//
// In a real application, this might execute:
//   - AI inference
//   - Video processing
//   - File uploads
//   - ETL pipelines
//   - Data imports
//
// For our demo, it simply simulates a long-running job.
type JobManager struct {
	broker *EventBroker
}

// NewJobManager creates a JobManager.
func NewJobManager(broker *EventBroker) *JobManager {
	return &JobManager{
		broker: broker,
	}
}

// StartJob launches a background job.
//
// It immediately returns while the job continues to run
// in its own goroutine.
func (jm *JobManager) StartJob(jobID string) {

	go func() {

		jm.broker.Publish(jobID, Event{
			Event: "status",
			Data:  "Job Started",
		})

		for progress := 10; progress <= 100; progress += 10 {

			time.Sleep(3 * time.Second)

			jm.broker.Publish(jobID, Event{
				Event: "progress",
				Data:  fmt.Sprintf("%d", progress),
			})
		}

		jm.broker.Publish(jobID, Event{
			Event: "completed",
			Data:  "Job Finished",
		})

	}()

}