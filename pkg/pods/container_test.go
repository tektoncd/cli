// Copyright © 2019 The Tekton Authors.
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

package pods

import (
	"strings"
	"testing"
	"time"

	"github.com/tektoncd/cli/pkg/pods/fake"
	"github.com/tektoncd/cli/pkg/test"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestContainer_fetch_logs(t *testing.T) {
	podName := "build-and-push-xyz"
	ns := "test"
	container1 := "step-build-app"
	container2 := "nop"

	ps := []*corev1.Pod{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:      podName,
				Namespace: ns,
			},
			Spec: corev1.PodSpec{
				Containers: []corev1.Container{
					{
						Name:  container1,
						Image: "step-build-app:latest",
					},
					{
						Name:  container2,
						Image: "override-with-nop:latest",
					},
				},
			},
		},
	}

	logs := fake.Logs(
		fake.PodLog(podName,
			fake.NewContainer(container1, "pushed blob sha256:7be8c1df53f934d63b71db8595212e2955fd30a9b0054eccf42d732f53ef136b"),
			fake.NewContainer(container2, "Task completed successfully"),
		),
	)

	cs, _ := test.SeedV1beta1TestData(t, test.Data{Pods: ps})

	pod := New(podName, ns, cs.Kube, fake.Streamer(logs))

	type testdata struct {
		container  string
		follow     bool
		timestamps bool
		expected   []Log
	}

	td := []testdata{
		{
			container: container1, follow: false, timestamps: false,
			expected: []Log{{
				PodName:       podName,
				ContainerName: container1,
				Log:           "pushed blob sha256:7be8c1df53f934d63b71db8595212e2955fd30a9b0054eccf42d732f53ef136b",
			}},
		},
		{
			container: container2, follow: false, timestamps: false,
			expected: []Log{{
				PodName:       podName,
				ContainerName: container2,
				Log:           "Task completed successfully",
			}},
		},
	}

	for _, d := range td {
		lr := pod.Container(d.container).LogReader(d.follow, d.timestamps)
		output, err := containerLogs(lr)

		if err != nil {
			t.Errorf("error occurred %v", err)
		}

		test.AssertOutput(t, d.expected, output)
	}
}

func TestContainer_fetch_logs_with_timestamps(t *testing.T) {
	podName := "build-and-push-xyz"
	ns := "test"
	containerName := "step-build-app"

	timestamp := "2024-01-02T03:04:05.123456789Z"
	parsedTimestamp, err := time.Parse(time.RFC3339Nano, timestamp)
	if err != nil {
		t.Fatal(err)
	}

	longMessage := strings.Repeat("a", 5000)

	tests := []struct {
		name         string
		input        string
		expectedLogs []Log
	}{
		{
			name:  "timestamp parsed and prefix stripped",
			input: timestamp + " build completed",
			expectedLogs: []Log{
				{
					Log:       "build completed",
					Timestamp: parsedTimestamp,
				},
			},
		},
		{
			name:  "long line remains one entry",
			input: timestamp + " " + longMessage,
			expectedLogs: []Log{
				{
					Log:       longMessage,
					Timestamp: parsedTimestamp,
				},
			},
		},
		{
			name:  "CRLF trimmed",
			input: timestamp + " build completed\r\nnext line",
			expectedLogs: []Log{
				{
					Log:       "build completed",
					Timestamp: parsedTimestamp,
				},
				{
					Log: "next line",
				},
			},
		},
		{
			name:  "non-timestamp line kept as-is",
			input: "not-a-timestamp build completed",
			expectedLogs: []Log{
				{
					Log: "not-a-timestamp build completed",
				},
			},
		},
	}

	ps := []*corev1.Pod{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:      podName,
				Namespace: ns,
			},
			Spec: corev1.PodSpec{
				Containers: []corev1.Container{
					{Name: containerName},
				},
			},
		},
	}

	cs, _ := test.SeedV1beta1TestData(t, test.Data{Pods: ps})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logs := fake.Logs(
				fake.PodLog(
					podName,
					fake.NewContainer(containerName, tt.input),
				),
			)

			pod := New(podName, ns, cs.Kube, fake.Streamer(logs))
			lr := pod.Container(containerName).LogReader(false, true)

			output, err := containerLogs(lr)
			if err != nil {
				t.Fatalf("error reading logs: %v", err)
			}

			if len(output) != len(tt.expectedLogs) {
				t.Fatalf(
					"got %d log entries, want %d",
					len(output),
					len(tt.expectedLogs),
				)
			}

			for i, want := range tt.expectedLogs {
				if output[i].Log != want.Log {
					t.Errorf(
						"entry %d: Log = %q, want %q",
						i,
						output[i].Log,
						want.Log,
					)
				}

				if !output[i].Timestamp.Equal(want.Timestamp) {
					t.Errorf(
						"entry %d: Timestamp = %v, want %v",
						i,
						output[i].Timestamp,
						want.Timestamp,
					)
				}
			}
		})
	}
}

func containerLogs(lr *LogReader) ([]Log, error) {
	logC, errC, err := lr.Read()

	output := []Log{}
	if err != nil {
		return output, err
	}

	for {
		select {
		case l, ok := <-logC:
			if !ok {
				return output, nil
			}
			output = append(output, l)

		case e, ok := <-errC:
			if !ok {
				return output, e
			}
		}
	}
}
