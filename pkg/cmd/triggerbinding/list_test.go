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

package triggerbinding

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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

func TestListTriggerBinding(t *testing.T) {
	now := time.Now()

	ns := []*corev1.Namespace{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "foo",
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "bar",
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "random",
			},
		},
	}

	tbs := []*v1beta1.TriggerBinding{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "tb0",
				Namespace:         "bar",
				CreationTimestamp: metav1.Time{Time: now.Add(-2 * time.Minute)},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "tb1",
				Namespace:         "foo",
				CreationTimestamp: metav1.Time{Time: now.Add(-2 * time.Minute)},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "tb2",
				Namespace:         "foo",
				CreationTimestamp: metav1.Time{Time: now.Add(-30 * time.Second)},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "tb3",
				Namespace:         "foo",
				CreationTimestamp: metav1.Time{Time: now.Add(-200 * time.Hour)},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:      "tb4",
				Namespace: "foo",
			},
		},
	}

	tests := []struct {
		name      string
		args      []string
		wantError bool
	}{
		{
			name:      "Invalid namespace",
			args:      []string{"list", "-n", "default"},
			wantError: true,
		},
		{
			name:      "No TriggerBinding",
			args:      []string{"list", "-n", "random"},
			wantError: false,
		},
		{
			name:      "Multiple TriggerBinding",
			args:      []string{"list", "-n", "foo"},
			wantError: false,
		},
		{
			name:      "by output as name",
			args:      []string{"list", "-n", "foo", "-o", "name"},
			wantError: false,
		},
		{
			name:      "Multiple TriggerBinding with output format",
			args:      []string{"list", "-n", "foo", "-o", "jsonpath={range .items[*]}{.metadata.name}{\"\\n\"}{end}"},
			wantError: false,
		},
		{
			name:      "TriggerBindings from all namespaces",
			args:      []string{"list", "--all-namespaces"},
			wantError: false,
		},
		{
			name:      "List TriggerBindings without headers",
			args:      []string{"list", "--no-headers"},
			wantError: false,
		},
		{
			name:      "List TriggerBindings from all namespaces without headers",
			args:      []string{"list", "--no-headers", "--all-namespaces"},
			wantError: false,
		},
	}

	p := command(t, tbs, now, ns)

	for _, td := range tests {
		t.Run(td.name, func(t *testing.T) {
			got, err := test.ExecuteCommand(Command(p), td.args...)

			if err != nil && !td.wantError {
				t.Errorf("Unexpected error: %v", err)
			}
			golden.Assert(t, got, strings.ReplaceAll(fmt.Sprintf("%s.golden", t.Name()), "/", "-"))
		})
	}
}

func command(t *testing.T, tbs []*v1beta1.TriggerBinding, now time.Time, ns []*corev1.Namespace) *test.Params {
	// fake clock advanced by 1 hour
	clock := clockwork.NewFakeClockAt(now)

	cs := test.SeedTestResources(t, triggertest.Resources{TriggerBindings: tbs, Namespaces: ns})
	cs.Triggers.Resources = cb.TriggersAPIResourceList("v1beta1", []string{"triggerbinding"})
	tdc := testDynamic.Options{}
	var utts []runtime.Object
	for _, tb := range tbs {
		utts = append(utts, cb.UnstructuredV1beta1TB(tb, "v1beta1"))
	}
	dc, err := tdc.Client(utts...)
	if err != nil {
		t.Errorf("unable to create dynamic client: %v", err)
	}
	return &test.Params{Tekton: cs.Pipeline, Clock: clock, Kube: cs.Kube, Triggers: cs.Triggers, Dynamic: dc}
}

// TestListTriggerBinding_ndjson verifies the --output ndjson and --output json --fields paths in the triggerbinding list command.
func TestListTriggerBinding_ndjson(t *testing.T) {
	now := time.Now()

	ns := []*corev1.Namespace{
		{ObjectMeta: metav1.ObjectMeta{Name: "namespace"}},
	}

	tbs := []*v1beta1.TriggerBinding{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "tb-a",
				Namespace:         "namespace",
				CreationTimestamp: metav1.Time{Time: now.Add(-1 * time.Minute)},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "tb-b",
				Namespace:         "namespace",
				CreationTimestamp: metav1.Time{Time: now.Add(-2 * time.Minute)},
			},
		},
	}

	newCmd := func() *cobra.Command {
		p := command(t, tbs, now, ns)
		return Command(p)
	}

	t.Run("ndjson output produces valid JSON lines", func(t *testing.T) {
		output, err := test.ExecuteCommand(newCmd(), "list", "-n", "namespace", "-o", "ndjson")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		lines := triggerbindingSplitNonEmpty(output)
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
		output, err := test.ExecuteCommand(newCmd(), "list", "-n", "namespace", "-o", "ndjson", "--fields", "metadata.name")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		lines := triggerbindingSplitNonEmpty(output)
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
		output, err := test.ExecuteCommand(newCmd(), "list", "-n", "namespace", "-o", "json", "--fields", "metadata.name")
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
		_, err := test.ExecuteCommand(newCmd(), "list", "-n", "namespace", "--fields", "metadata.name")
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

func triggerbindingSplitNonEmpty(s string) []string {
	var out []string
	for _, line := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		if line != "" {
			out = append(out, line)
		}
	}
	return out
}

func TestTriggerBindingList_empty(t *testing.T) {
	now := time.Now()

	ns := []*corev1.Namespace{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "foo",
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "bar",
			},
		},
	}

	tb := []*v1beta1.TriggerBinding{}
	listtb := command(t, tb, now, ns)

	out, _ := test.ExecuteCommand(Command(listtb), "list", "--all-namespaces")
	test.AssertOutput(t, emptyMsg+"\n", out)
}
