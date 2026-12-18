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
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/tektoncd/cli/pkg/cli"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("write failed")
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestWriterReturnsJSONEncodingError(t *testing.T) {
	logs := make(chan Log, 1)
	logs <- Log{Task: "task", Step: "step", Log: "message"}
	close(logs)

	err := NewWriter(LogTypeTask, false).WithOutput("json").Write(&cli.Stream{
		Out: failingWriter{},
		Err: failingWriter{},
	}, logs, nil)
	if err == nil {
		t.Fatal("expected encoding error")
	}
	if !strings.Contains(err.Error(), "write failed") {
		t.Fatalf("error = %v, want underlying writer error", err)
	}
}

func TestWriterReturnsShortWrite(t *testing.T) {
	logs := make(chan Log, 1)
	logs <- Log{Task: "task", Step: "step", Log: "message"}
	close(logs)

	err := NewWriter(LogTypeTask, false).WithOutput("json").Write(&cli.Stream{Out: shortWriter{}}, logs, nil)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("error = %v, want io.ErrShortWrite", err)
	}
}

func TestWriterWritesJSONRecord(t *testing.T) {
	logs := make(chan Log, 1)
	logs <- Log{Task: "task", Step: "step", Log: "message"}
	close(logs)
	var out bytes.Buffer

	if err := NewWriter(LogTypeTask, false).WithOutput("json").Write(&cli.Stream{Out: &out}, logs, nil); err != nil {
		t.Fatalf("Write() = %v", err)
	}
	if got, want := out.String(), "{\"task\":\"task\",\"step\":\"step\",\"message\":\"message\"}\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestWriterJSONPrintsReaderErrors(t *testing.T) {
	logs := make(chan Log)
	errs := make(chan error, 2)

	readerErr1 := errors.New("failed to fetch pod logs")
	readerErr2 := errors.New("container failed")
	errs <- readerErr1
	errs <- readerErr2
	close(errs)
	close(logs)

	var stderr bytes.Buffer
	err := NewWriter(LogTypeTask, false).WithOutput("json").Write(&cli.Stream{
		Out: &bytes.Buffer{},
		Err: &stderr,
	}, logs, errs)

	if err != nil {
		t.Fatalf("Write() error = %v, want nil", err)
	}

	if !strings.Contains(stderr.String(), readerErr1.Error()) {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), readerErr1)
	}
	if !strings.Contains(stderr.String(), readerErr2.Error()) {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), readerErr2)
	}
}

func TestWriterHumanReadablePrintsErrors(t *testing.T) {
	logs := make(chan Log)
	errs := make(chan error, 1)

	readerErr := errors.New("failed to fetch pod logs")
	errs <- readerErr
	close(errs)
	close(logs)

	var stderr bytes.Buffer
	err := NewWriter(LogTypeTask, false).Write(&cli.Stream{
		Out: &bytes.Buffer{},
		Err: &stderr,
	}, logs, errs)

	if err != nil {
		t.Fatalf("expected nil error in human-readable mode, got %v", err)
	}
	if !strings.Contains(stderr.String(), readerErr.Error()) {
		t.Errorf("stderr = %q, want it to contain %q", stderr.String(), readerErr)
	}
}

func TestWriterWritesJSONWithDisplayName(t *testing.T) {
	logC := make(chan Log, 1)
	errC := make(chan error)

	logC <- Log{
		Task:            "build",
		TaskDisplayName: "Build the app",
		Step:            "step",
		Log:             "message",
	}
	close(logC)
	close(errC)

	var out bytes.Buffer
	stream := &cli.Stream{
		Out: &out,
		Err: io.Discard,
	}

	writer := NewWriter(LogTypeTask, false).WithOutput("json").
		WithDisplayName(true)

	if err := writer.Write(stream, logC, errC); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	want := "{\"task\":\"build\",\"displayName\":\"Build the app\",\"step\":\"step\",\"message\":\"message\"}\n"

	if got := out.String(); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestWriterWritesJSONWithoutDisplayName(t *testing.T) {
	logs := make(chan Log, 1)
	logs <- Log{
		Task:            "build",
		TaskDisplayName: "Build the app",
		Step:            "step",
		Log:             "message",
	}
	close(logs)

	var out bytes.Buffer

	writer := NewWriter(LogTypeTask, false).WithOutput("json")

	if err := writer.Write(&cli.Stream{Out: &out}, logs, nil); err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	want := "{\"task\":\"build\",\"step\":\"step\",\"message\":\"message\"}\n"

	if got := out.String(); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}
