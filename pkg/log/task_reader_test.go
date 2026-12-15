// Copyright © 2026 The Tekton Authors.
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

package log

import (
	"testing"

	"github.com/tektoncd/cli/pkg/cli"
	fakek8s "k8s.io/client-go/kubernetes/fake"
)

// TestReadPodLogs_ErrCNotClosedEarly guards against errC being closed while
// the pod-reading goroutine can still send on it. With no pod error channel,
// the forwarding goroutine used to finish and close errC before the second
// goroutine was added to the WaitGroup, so the "pod not found" error below
// panicked with "send on closed channel".
func TestReadPodLogs_ErrCNotClosedEarly(t *testing.T) {
	r := &Reader{
		ns:      "ns",
		run:     "run",
		task:    "task",
		clients: &cli.Clients{Kube: fakek8s.NewSimpleClientset()},
	}

	for i := 0; i < 20000; i++ {
		podC := make(chan string, 1)
		podC <- "missing-pod"
		close(podC)

		logC, errC := r.readPodLogs(podC, nil, false, false)

		errs := 0
		for logC != nil || errC != nil {
			select {
			case _, ok := <-logC:
				if !ok {
					logC = nil
				}
			case err, ok := <-errC:
				if !ok {
					errC = nil
					continue
				}
				if err != nil {
					errs++
				}
			}
		}
		if errs != 1 {
			t.Fatalf("iteration %d: got %d errors, want 1", i, errs)
		}
	}
}
