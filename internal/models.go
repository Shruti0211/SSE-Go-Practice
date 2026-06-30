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

// Event represents one Server-Sent Event.
//
// It is NOT the exact wire format.
// It is an in-memory representation that we'll later convert
// into:
//
// event: progress
// data: 50
//
// before writing it to the HTTP response.
type Event struct {
	Event string
	Data  string
}