// Copyright © 2020 The Tekton Authors.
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

package clustertriggerbinding

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	"github.com/spf13/cobra"
	"github.com/tektoncd/cli/pkg/exitcode"
	"github.com/tektoncd/cli/pkg/test"
	cb "github.com/tektoncd/cli/pkg/test/builder"
	testDynamic "github.com/tektoncd/cli/pkg/test/dynamic"
	"github.com/tektoncd/triggers/pkg/apis/triggers/v1beta1"
	triggertest "github.com/tektoncd/triggers/test"
	"gotest.tools/v3/golden"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestListClusterTriggerBinding(t *testing.T) {
	now := time.Now()

	ctbs := []*v1beta1.ClusterTriggerBinding{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "ctb1",
				CreationTimestamp: metav1.Time{Time: now.Add(-2 * time.Minute)},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "ctb2",
				CreationTimestamp: metav1.Time{Time: now.Add(-30 * time.Second)},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "ctb3",
				CreationTimestamp: metav1.Time{Time: now.Add(-200 * time.Hour)},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "ctb4",
			},
		},
	}

	tests := []struct {
		name      string
		command   *cobra.Command
		args      []string
		wantError bool
	}{
		{
			name:      "No ClusterTriggerBindings",
			command:   command(t, []*v1beta1.ClusterTriggerBinding{}, now),
			args:      []string{"list"},
			wantError: false,
		},
		{
			name:      "Multiple ClusterTriggerBindings",
			command:   command(t, ctbs, now),
			args:      []string{"list", "-n", "foo"},
			wantError: false,
		},
		{
			name:      "By output as name",
			command:   command(t, ctbs, now),
			args:      []string{"list", "-n", "foo", "-o", "name"},
			wantError: false,
		},
		{
			name:      "Multiple ClusterTriggerBindings with output format",
			command:   command(t, ctbs, now),
			args:      []string{"list", "-o", "jsonpath={range .items[*]}{.metadata.name}{\"\\n\"}{end}"},
			wantError: false,
		},
		{
			name:      "List ClusterTriggerBindings without headers",
			command:   command(t, ctbs, now),
			args:      []string{"list", "--no-headers"},
			wantError: false,
		},
	}

	for _, td := range tests {
		t.Run(td.name, func(t *testing.T) {
			got, err := test.ExecuteCommand(td.command, td.args...)

			if err != nil && !td.wantError {
				t.Errorf("Unexpected error: %v", err)
			}
			golden.Assert(t, got, strings.ReplaceAll(fmt.Sprintf("%s.golden", t.Name()), "/", "-"))
		})
	}
}

func command(t *testing.T, ctbs []*v1beta1.ClusterTriggerBinding, now time.Time) *cobra.Command {
	// fake clock advanced by 1 hour
	clock := clockwork.NewFakeClockAt(now)

	cs := test.SeedTestResources(t, triggertest.Resources{ClusterTriggerBindings: ctbs})
	cs.Triggers.Resources = cb.TriggersAPIResourceList("v1beta1", []string{"clustertriggerbinding"})
	tdc := testDynamic.Options{}
	var utts []runtime.Object
	for _, ctb := range ctbs {
		utts = append(utts, cb.UnstructuredV1beta1CTB(ctb, "v1beta1"))
	}
	dc, err := tdc.Client(utts...)
	if err != nil {
		t.Errorf("unable to create dynamic client: %v", err)
	}
	p := &test.Params{Triggers: cs.Triggers, Kube: cs.Kube, Dynamic: dc, Tekton: cs.Pipeline, Clock: clock}
	return Command(p)
}

// TestListClusterTriggerBinding_ndjson verifies the --output ndjson and --output json --fields paths in the clustertriggerbinding list command.
func TestListClusterTriggerBinding_ndjson(t *testing.T) {
	now := time.Now()

	ctbs := []*v1beta1.ClusterTriggerBinding{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "ctb-a",
				CreationTimestamp: metav1.Time{Time: now.Add(-1 * time.Minute)},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "ctb-b",
				CreationTimestamp: metav1.Time{Time: now.Add(-2 * time.Minute)},
			},
		},
	}

	newCmd := func() *cobra.Command {
		return command(t, ctbs, now)
	}

	t.Run("ndjson output produces valid JSON lines", func(t *testing.T) {
		output, err := test.ExecuteCommand(newCmd(), "list", "-o", "ndjson")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		lines := clustertriggerbindingSplitNonEmpty(output)
		if len(lines) != 2 {
			t.Fatalf("expected 2 lines, got %d:\n%s", len(lines), output)
		}
		for i, line := range lines {
			var m map[string]any
			if err := json.Unmarshal([]byte(line), &m); err != nil {
				t.Errorf("line %d is not valid JSON: %v", i, err)
			}
		}
	})

	t.Run("ndjson with --fields narrows output", func(t *testing.T) {
		output, err := test.ExecuteCommand(newCmd(), "list", "-o", "ndjson", "--fields", "metadata.name")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		lines := clustertriggerbindingSplitNonEmpty(output)
		if len(lines) != 2 {
			t.Fatalf("expected 2 lines, got %d", len(lines))
		}
		for i, line := range lines {
			var m map[string]any
			if err := json.Unmarshal([]byte(line), &m); err != nil {
				t.Errorf("line %d is not valid JSON: %v", i, err)
				continue
			}
			meta, ok := m["metadata"].(map[string]any)
			if !ok {
				t.Errorf("line %d: expected metadata key", i)
				continue
			}
			if _, ok := meta["name"]; !ok {
				t.Errorf("line %d: expected metadata.name", i)
			}
			if len(m) != 1 {
				t.Errorf("line %d: expected only metadata key, got %v", i, m)
			}
		}
	})

	t.Run("-o json --fields narrows output", func(t *testing.T) {
		output, err := test.ExecuteCommand(newCmd(), "list", "-o", "json", "--fields", "metadata.name")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		var result struct {
			Items []map[string]any `json:"items"`
		}
		if err := json.Unmarshal([]byte(output), &result); err != nil {
			t.Fatalf("output is not valid JSON: %v", err)
		}
		if len(result.Items) != 2 {
			t.Fatalf("expected 2 items, got %d", len(result.Items))
		}
		for i, item := range result.Items {
			meta, ok := item["metadata"].(map[string]any)
			if !ok {
				t.Errorf("item %d: expected metadata key", i)
				continue
			}
			if _, ok := meta["name"]; !ok {
				t.Errorf("item %d: expected metadata.name", i)
			}
			if len(item) != 1 {
				t.Errorf("item %d: expected only metadata key, got %v", i, item)
			}
		}
	})

	t.Run("--fields without json/ndjson returns an error", func(t *testing.T) {
		_, err := test.ExecuteCommand(newCmd(), "list", "--fields", "metadata.name")
		if err == nil {
			t.Fatal("expected an error when --fields is used with table output")
		}
		if !strings.Contains(err.Error(), "--fields is only supported with --output json or --output ndjson") {
			t.Errorf("unexpected error message: %v", err)
		}
		if got := exitcode.CodeFrom(err); got != exitcode.InvalidInput {
			t.Errorf("CodeFrom(--fields without json/ndjson) = %d, want %d (%v)", got, exitcode.InvalidInput, err)
		}
	})
}

func clustertriggerbindingSplitNonEmpty(s string) []string {
	var out []string
	for _, line := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}
