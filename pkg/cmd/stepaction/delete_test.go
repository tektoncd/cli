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

package stepaction

import (
	"context"
	"fmt"
	"io"
	"strings"
	"testing"

	"github.com/tektoncd/cli/pkg/exitcode"
	"github.com/tektoncd/cli/pkg/test"
	"gotest.tools/v3/golden"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestStepActionDelete(t *testing.T) {
	tests := []struct {
		name        string
		args        []string
		inputStream io.Reader
		wantError   bool
		deleted     []string
		remaining   []string
	}{
		{
			name:      "With force delete flag (shorthand)",
			args:      []string{"rm", "kaniko", "-n", "foo", "-f"},
			deleted:   []string{"kaniko"},
			remaining: []string{"git-clone"},
		},
		{
			name:    "With force delete flag, multiple StepActions",
			args:    []string{"rm", "kaniko", "git-clone", "-n", "foo", "--force"},
			deleted: []string{"kaniko", "git-clone"},
		},
		{
			name:        "Without force delete flag, reply no",
			args:        []string{"rm", "kaniko", "-n", "foo"},
			inputStream: strings.NewReader("n"),
			wantError:   true,
			remaining:   []string{"kaniko", "git-clone"},
		},
		{
			name:        "Without force delete flag, reply yes",
			args:        []string{"rm", "kaniko", "-n", "foo"},
			inputStream: strings.NewReader("y"),
			deleted:     []string{"kaniko"},
			remaining:   []string{"git-clone"},
		},
		{
			name:      "Remove non existent resource",
			args:      []string{"rm", "missing", "-n", "foo"},
			wantError: true,
			remaining: []string{"kaniko", "git-clone"},
		},
		{
			name:      "Remove non existent and existing resources",
			args:      []string{"rm", "missing", "kaniko", "-n", "foo", "-f"},
			wantError: true,
			deleted:   []string{"kaniko"},
			remaining: []string{"git-clone"},
		},
		{
			name:        "Delete all with prompt",
			args:        []string{"delete", "--all", "-n", "foo"},
			inputStream: strings.NewReader("y"),
			deleted:     []string{"kaniko", "git-clone"},
		},
		{
			name:    "Delete all with -f",
			args:    []string{"delete", "--all", "-f", "-n", "foo"},
			deleted: []string{"kaniko", "git-clone"},
		},
		{
			name:      "Error from using StepAction name with --all",
			args:      []string{"delete", "kaniko", "--all", "-n", "foo"},
			wantError: true,
			remaining: []string{"kaniko", "git-clone"},
		},
		{
			name:      "Error from using delete with no names or --all",
			args:      []string{"delete", "-n", "foo"},
			wantError: true,
			remaining: []string{"kaniko", "git-clone"},
		},
		{
			name:    "Output json",
			args:    []string{"rm", "kaniko", "-n", "foo", "-o", "json"},
			deleted: []string{"kaniko"},
		},
		{
			name:    "Output yaml",
			args:    []string{"rm", "kaniko", "-n", "foo", "-o", "yaml"},
			deleted: []string{"kaniko"},
		},
		{
			name:    "Delete all with output json",
			args:    []string{"delete", "--all", "-n", "foo", "-o", "json"},
			deleted: []string{"kaniko", "git-clone"},
		},
		{
			name:    "Delete all with output yaml",
			args:    []string{"delete", "--all", "-n", "foo", "-o", "yaml"},
			deleted: []string{"kaniko", "git-clone"},
		},
		{
			name:      "Invalid output format",
			args:      []string{"rm", "kaniko", "-n", "foo", "-o", "csv"},
			wantError: true,
			remaining: []string{"kaniko"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dc := newDynamicClient(t, testStepActions())
			c := Command(newParams(t, dc))
			if tt.inputStream != nil {
				c.SetIn(tt.inputStream)
			}

			out, err := test.ExecuteCommand(c, tt.args...)
			if tt.wantError {
				if err == nil {
					t.Fatal("error expected here")
				}
				out = err.Error()
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			golden.Assert(t, out, strings.ReplaceAll(fmt.Sprintf("%s.golden", t.Name()), "/", "-"))

			sas := dc.Resource(stepactionGroupResource).Namespace("foo")
			for _, name := range tt.deleted {
				if _, err := sas.Get(context.TODO(), name, metav1.GetOptions{}); err == nil {
					t.Errorf("StepAction %s still exists", name)
				}
			}
			for _, name := range tt.remaining {
				if _, err := sas.Get(context.TODO(), name, metav1.GetOptions{}); err != nil {
					t.Errorf("StepAction %s should still exist: %v", name, err)
				}
			}
		})
	}
}

func TestStepActionDelete_NotFoundExitCode(t *testing.T) {
	dc := newDynamicClient(t, testStepActions())
	_, err := test.ExecuteCommand(Command(newParams(t, dc)), "delete", "missing", "-n", "foo", "-f")
	if got := exitcode.CodeFrom(err); got != exitcode.NotFound {
		t.Errorf("exit code = %d, want %d", got, exitcode.NotFound)
	}
}

func TestStepActionDelete_OtherNamespaceUntouched(t *testing.T) {
	dc := newDynamicClient(t, testStepActions())
	if _, err := test.ExecuteCommand(Command(newParams(t, dc)), "delete", "--all", "-f", "-n", "foo"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := dc.Resource(stepactionGroupResource).Namespace("bar").Get(context.TODO(), "lint", metav1.GetOptions{}); err != nil {
		t.Errorf("StepAction lint in namespace bar should still exist: %v", err)
	}
}
