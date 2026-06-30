<!--
 Copyright 2026 smahajkt
 
 Licensed under the Apache License, Version 2.0 (the "License");
 you may not use this file except in compliance with the License.
 You may obtain a copy of the License at
 
     http://www.apache.org/licenses/LICENSE-2.0
 
 Unless required by applicable law or agreed to in writing, software
 distributed under the License is distributed on an "AS IS" BASIS,
 WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 See the License for the specific language governing permissions and
 limitations under the License.
-->


--------------------------------------------

In the SSE protocol, any line beginning with : is a comment.

The browser's parser sees

: keepalive

and simply ignores it.


--------------------------------------------

2. How would I describe this project in an interview?

This is where most candidates undersell their work.

Don't say:

"I made an SSE demo."

That sounds like a tutorial.

Instead, describe the engineering problem.

Elevator pitch (30 seconds)

I built a real-time job progress streaming service in Go using Server-Sent Events. The application starts long-running background jobs asynchronously and streams live progress updates to connected clients over a single persistent HTTP connection without polling.

That already sounds much stronger.

One-minute explanation

The project consists of three main components:

A JobManager that executes background work in goroutines.
An EventBroker that implements an in-memory publish/subscribe mechanism using Go channels.
An HTTP layer that exposes REST endpoints to start jobs and an SSE endpoint that streams events to subscribed clients.

The frontend connects using the browser's EventSource API and receives progress updates in real time.

Notice how we didn't even mention HTML.

The interesting part is the backend.

If they ask about the architecture

I would draw something like this.

              POST /jobs
                   │
                   ▼
            JobManager
                   │
            Publish(Event)
                   │
                   ▼
             EventBroker
          /              \
         /                \
Browser A              Browser B

Then I'd explain:

The JobManager doesn't know anything about HTTP. It simply publishes events. The EventBroker distributes those events to all subscribed clients. The HTTP handlers are responsible only for translating those events into the SSE protocol.

Interviewers love hearing about separation of concerns.

If they ask "Why didn't you use WebSockets?"

This is probably the most common follow-up.

You can answer:

My communication was unidirectional. The client only needed to receive updates from the server. SSE is simpler than WebSockets because it works over standard HTTP, supports automatic reconnection, and integrates naturally with browser APIs.

That demonstrates that you chose the technology intentionally.

If they ask "How does the server know which client gets which event?"

You can explain:

Each job has a list of subscribers maintained by the EventBroker. When a client subscribes to a job, it receives a dedicated Go channel. The broker publishes events by iterating over the subscribers for that job and sending the event through each client's channel.

This answer shows that you understand the data structures behind the implementation.

If they ask "How does concurrency work?"

This is a great opportunity to discuss Go.

You could say:

Every background job runs in its own goroutine. Each connected client also waits independently for events on its own channel. Go's select statement allows the HTTP handler to react to multiple asynchronous sources, such as incoming job events, heartbeat timers, or client disconnections.

If they ask "What production improvements would you make?"

This is where you can really stand out.

I'd mention things like:

Buffered channels so one slow client doesn't block everyone else.
Heartbeat messages to keep long-lived connections alive through proxies and load balancers.
Persistent event history plus Last-Event-ID support so reconnecting clients can catch up on missed events.
Authentication and authorization to ensure clients can only subscribe to jobs they own.
Scalability by replacing the in-memory broker with a distributed messaging system like Kafka or Redis Pub/Sub if the service runs across multiple instances.

These improvements show that you understand the difference between a learning project and a production-ready system.