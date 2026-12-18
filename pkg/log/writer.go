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

package log //nolint:revive

import (
	"encoding/json"
	"fmt"
	"io"
	"time"

	"github.com/tektoncd/cli/pkg/cli"
	"github.com/tektoncd/cli/pkg/formatted"
)

type fullWriter struct {
	io.Writer
}

func (w fullWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if err == nil && n != len(p) {
		err = io.ErrShortWrite
	}
	return n, err
}

// Writer helps logging pod"s log
type Writer struct {
	fmt         *formatted.Color
	logType     string
	prefixing   bool
	displayName bool
	output      string
}

// NewWriter returns the new instance of LogWriter
func NewWriter(logType string, prefixing bool) *Writer {
	return &Writer{
		fmt:       formatted.NewColor(),
		logType:   logType,
		prefixing: prefixing,
	}
}

// WithOutput sets the output format.
func (lw *Writer) WithOutput(output string) *Writer {
	lw.output = output
	return lw
}

// WithDisplayName sets the display name
func (lw *Writer) WithDisplayName(displayName bool) *Writer {
	lw.displayName = displayName
	return lw
}

// Write formats pod logs.
func (lw *Writer) Write(s *cli.Stream, logC <-chan Log, errC <-chan error) error {
	type jsonLogEntry struct {
		Task        string `json:"task,omitempty"`
		DisplayName string `json:"displayName,omitempty"`
		Step        string `json:"step,omitempty"`
		Timestamp   string `json:"timestamp,omitempty"`
		Message     string `json:"message"`
	}

	encoder := json.NewEncoder(fullWriter{Writer: s.Out})
	encoder.SetEscapeHTML(false) // Prevents escaping <, >, & in log messages

	for logC != nil || errC != nil {
		select {
		case l, ok := <-logC:
			if !ok {
				logC = nil
				continue
			}

			if l.EndOfStep {
				if lw.output != formatted.OutputJSON {
					fmt.Fprintf(s.Out, "\n")
				}
				continue
			}

			if lw.output == formatted.OutputJSON {
				entry := jsonLogEntry{
					Task:    l.Task,
					Step:    l.Step,
					Message: l.Log,
				}

				if lw.displayName && l.TaskDisplayName != "" {
					entry.DisplayName = l.TaskDisplayName
				}

				if !l.Timestamp.IsZero() {
					entry.Timestamp = l.Timestamp.Format(time.RFC3339Nano)
				}

				// Encode() automatically flushes and adds a newline (NDJSON)
				if err := encoder.Encode(entry); err != nil {
					return fmt.Errorf("failed to encode log entry: %w", err)
				}
				continue
			}

			// Preserve display-name behavior for human-readable output.
			if lw.displayName && l.TaskDisplayName != "" {
				l.Task = l.TaskDisplayName
			}

			if lw.prefixing {
				switch lw.logType {
				case LogTypePipeline:
					lw.fmt.Rainbow.Fprintf(l.Step, s.Out, "[%s : %s] ", l.Task, l.Step)
				case LogTypeTask:
					lw.fmt.Rainbow.Fprintf(l.Step, s.Out, "[%s] ", l.Step)
				}
			}

			if !l.Timestamp.IsZero() {
				fmt.Fprintf(s.Out, "%s ", l.Timestamp.Format("2006-01-02T15:04:05.000000000Z07:00"))
			}

			fmt.Fprintf(s.Out, "%s\n", l.Log)

		case e, ok := <-errC:
			if !ok {
				errC = nil
				continue
			}

			if lw.output == formatted.OutputJSON {
				if err := json.NewEncoder(s.Err).Encode(struct {
					Error string `json:"error"`
				}{Error: e.Error()}); err != nil {
					return fmt.Errorf("failed to encode error: %w", err)
				}
			} else {
				lw.fmt.Error(s.Err, "%s\n", e)
			}
		}
	}

	return nil
}
