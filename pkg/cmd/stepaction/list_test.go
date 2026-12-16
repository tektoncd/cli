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
	"fmt"
	"strings"
	"testing"

	"github.com/tektoncd/cli/pkg/test"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline/v1beta1"
	"gotest.tools/v3/golden"
)

func TestStepActionList(t *testing.T) {
	tests := []struct {
		name        string
		stepActions []*v1beta1.StepAction
		args        []string
		wantError   bool
	}{
		{
			name:        "Namespace",
			stepActions: testStepActions(),
			args:        []string{"list", "-n", "foo"},
		},
		{
			name:        "No StepActions",
			stepActions: nil,
			args:        []string{"list", "-n", "foo"},
		},
		{
			name:        "All namespaces",
			stepActions: testStepActions(),
			args:        []string{"list", "-A"},
		},
		{
			name:        "All namespaces without headers",
			stepActions: testStepActions(),
			args:        []string{"list", "-A", "--no-headers"},
		},
		{
			name:        "Without headers in reverse",
			stepActions: testStepActions(),
			args:        []string{"list", "-n", "foo", "--no-headers", "--reverse"},
		},
		{
			name:        "Limit",
			stepActions: testStepActions(),
			args:        []string{"list", "-n", "foo", "--limit", "1"},
		},
		{
			name:        "Negative limit",
			stepActions: testStepActions(),
			args:        []string{"list", "-n", "foo", "--limit", "-1"},
			wantError:   true,
		},
		{
			name:        "Label selector",
			stepActions: testStepActions(),
			args:        []string{"list", "-n", "foo", "--label", "app=git"},
		},
		{
			name:        "Output name",
			stepActions: testStepActions(),
			args:        []string{"list", "-n", "foo", "-o", "name"},
		},
		{
			name:        "Output json",
			stepActions: testStepActions(),
			args:        []string{"list", "-n", "foo", "-o", "json"},
		},
		{
			name:        "Output yaml",
			stepActions: testStepActions(),
			args:        []string{"list", "-n", "foo", "-o", "yaml"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newParams(t, newDynamicClient(t, tt.stepActions))
			out, err := test.ExecuteCommand(Command(p), tt.args...)
			if tt.wantError {
				if err == nil {
					t.Fatal("error expected here")
				}
				out = err.Error()
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			golden.Assert(t, out, strings.ReplaceAll(fmt.Sprintf("%s.golden", t.Name()), "/", "-"))
		})
	}
}
