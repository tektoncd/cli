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

package formatted_test

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/tektoncd/cli/pkg/formatted"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	duckv1 "knative.dev/pkg/apis/duck/v1"
)

func makePRList() *v1.PipelineRunList {
	return &v1.PipelineRunList{
		Items: []v1.PipelineRun{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pr-1",
					Namespace: "default",
				},
				Status: v1.PipelineRunStatus{
					Status: duckv1.Status{
						Conditions: duckv1.Conditions{
							{Reason: "Succeeded"},
						},
					},
				},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pr-2",
					Namespace: "default",
				},
			},
		},
	}
}

func TestPrintNDJSON_allFields(t *testing.T) {
	var buf bytes.Buffer
	if err := formatted.PrintNDJSON(&buf, makePRList(), nil, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := splitLines(buf.String())
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}

	for i, line := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Errorf("line %d is not valid JSON: %v", i, err)
		}
	}
}

func TestPrintNDJSON_fieldSelection(t *testing.T) {
	var buf bytes.Buffer
	if err := formatted.PrintNDJSON(&buf, makePRList(), []string{"metadata.name", "metadata.namespace"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := splitLines(buf.String())
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}

	for i, line := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Errorf("line %d is not valid JSON: %v", i, err)
		}
		meta, ok := m["metadata"].(map[string]any)
		if !ok {
			t.Errorf("line %d: expected metadata key", i)
			continue
		}
		if _, ok := meta["name"]; !ok {
			t.Errorf("line %d: expected metadata.name key", i)
		}
		if _, ok := meta["namespace"]; !ok {
			t.Errorf("line %d: expected metadata.namespace key", i)
		}
		// status should not be present
		if _, ok := m["status"]; ok {
			t.Errorf("line %d: unexpected status key", i)
		}
	}
}

func TestPrintNDJSON_singleTopLevelField(t *testing.T) {
	var buf bytes.Buffer
	if err := formatted.PrintNDJSON(&buf, makePRList(), []string{"metadata"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := splitLines(buf.String())
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}

	for i, line := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Errorf("line %d is not valid JSON: %v", i, err)
		}
		if _, ok := m["metadata"]; !ok {
			t.Errorf("line %d: expected metadata key", i)
		}
		if len(m) != 1 {
			t.Errorf("line %d: expected only 1 top-level key, got %d", i, len(m))
		}
	}
}

func TestPrintNDJSON_unknownFieldIgnored(t *testing.T) {
	var buf bytes.Buffer
	if err := formatted.PrintNDJSON(&buf, makePRList(), []string{"metadata.name", "does.not.exist"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := splitLines(buf.String())
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}

	for i, line := range lines {
		var m map[string]any
		if err := json.Unmarshal([]byte(line), &m); err != nil {
			t.Errorf("line %d is not valid JSON: %v", i, err)
		}
		meta, ok := m["metadata"].(map[string]any)
		if !ok {
			t.Errorf("line %d: expected metadata key", i)
			continue
		}
		if _, ok := meta["name"]; !ok {
			t.Errorf("line %d: expected metadata.name", i)
		}
	}
}

func TestPrintNDJSON_emptyList(t *testing.T) {
	var buf bytes.Buffer
	empty := &v1.PipelineRunList{}
	if err := formatted.PrintNDJSON(&buf, empty, nil, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if buf.Len() != 0 {
		t.Errorf("expected empty output for empty list, got %q", buf.String())
	}
}

// TestPrintNDJSON_nullValuePreserved ensures that a field explicitly set to nil
// in the source (e.g. status.completionTime for a running PipelineRun) is
// emitted as JSON null rather than being dropped.
func TestPrintNDJSON_nullValuePreserved(t *testing.T) {
	// A typed PipelineRun can't exercise this: CompletionTime has an
	// `omitempty` json tag, so a nil value is dropped entirely by
	// unstructured conversion rather than surviving as an explicit null.
	// Build the list item directly so status.completionTime is present
	// with a literal nil value, as it would be for a running PipelineRun
	// read back from the API server.
	list := &unstructured.UnstructuredList{
		Items: []unstructured.Unstructured{
			{
				Object: map[string]any{
					"metadata": map[string]any{"name": "running", "namespace": "default"},
					"status": map[string]any{
						"completionTime": nil,
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := formatted.PrintNDJSON(&buf, list, []string{"metadata.name", "status.completionTime"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	lines := splitLines(buf.String())
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &m); err != nil {
		t.Fatalf("line is not valid JSON: %v", err)
	}
	meta, ok := m["metadata"].(map[string]any)
	if !ok {
		t.Fatalf("expected metadata key")
	}
	if _, ok := meta["name"]; !ok {
		t.Errorf("expected metadata.name to be present")
	}

	status, ok := m["status"].(map[string]any)
	if !ok {
		t.Fatalf("expected status key")
	}
	completionTime, ok := status["completionTime"]
	if !ok {
		t.Fatalf("expected status.completionTime key to be present in output")
	}
	if completionTime != nil {
		t.Errorf("expected status.completionTime to be null, got %v", completionTime)
	}
}

func TestPrintJSON_allFields(t *testing.T) {
	var buf bytes.Buffer
	if err := formatted.PrintJSON(&buf, makePRList(), nil, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	// The entire object should be serialized
	if _, ok := result["items"]; !ok {
		t.Error("expected items field in JSON output when no fields specified")
	}
}

func TestPrintJSON_fieldSelection(t *testing.T) {
	var buf bytes.Buffer
	if err := formatted.PrintJSON(&buf, makePRList(), []string{"metadata.name", "metadata.namespace"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	items, ok := result["items"].([]any)
	if !ok {
		t.Fatal("expected items array")
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	for i, item := range items {
		m, ok := item.(map[string]any)
		if !ok {
			t.Errorf("item %d is not a map", i)
			continue
		}
		meta, ok := m["metadata"].(map[string]any)
		if !ok {
			t.Errorf("item %d: expected metadata key", i)
			continue
		}
		if _, ok := meta["name"]; !ok {
			t.Errorf("item %d: expected metadata.name key", i)
		}
		if _, ok := meta["namespace"]; !ok {
			t.Errorf("item %d: expected metadata.namespace key", i)
		}
		// status should not be present
		if _, ok := m["status"]; ok {
			t.Errorf("item %d: unexpected status key", i)
		}
	}
}

func TestPrintJSON_emptyList(t *testing.T) {
	var buf bytes.Buffer
	empty := &v1.PipelineRunList{}
	if err := formatted.PrintJSON(&buf, empty, []string{"metadata.name"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var result map[string]any
	if err := json.Unmarshal(buf.Bytes(), &result); err != nil {
		t.Fatalf("output is not valid JSON: %v", err)
	}

	items, ok := result["items"].([]any)
	if !ok {
		t.Fatal("expected items array")
	}

	if len(items) != 0 {
		t.Errorf("expected empty items array, got %d items", len(items))
	}
}

func TestPrintNDJSON_arrayIndexing(t *testing.T) {
	// Create a PipelineRun with conditions array
	prList := &v1.PipelineRunList{
		Items: []v1.PipelineRun{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "pr-with-conditions",
					Namespace: "default",
				},
				Status: v1.PipelineRunStatus{
					Status: duckv1.Status{
						Conditions: duckv1.Conditions{
							{Reason: "Succeeded", Type: "Ready"},
							{Reason: "Running", Type: "InProgress"},
						},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	// Request first condition's reason using array indexing
	if err := formatted.PrintNDJSON(&buf, prList, []string{"metadata.name", "status.conditions[0].reason"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := splitLines(buf.String())
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}

	var m map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &m); err != nil {
		t.Fatalf("line is not valid JSON: %v", err)
	}

	// Check metadata.name
	meta, ok := m["metadata"].(map[string]any)
	if !ok {
		t.Fatal("expected metadata key")
	}
	if name, ok := meta["name"].(string); !ok || name != "pr-with-conditions" {
		t.Errorf("expected metadata.name='pr-with-conditions', got %v", meta["name"])
	}

	// Check status.conditions[0].reason
	// When we select conditions[0].reason, the result should rebuild conditions
	// as a real array: status -> conditions -> [0] -> reason
	status, ok := m["status"].(map[string]any)
	if !ok {
		t.Fatal("expected status key")
	}

	conditions, ok := status["conditions"].([]any)
	if !ok {
		t.Fatalf("expected status.conditions to be an array, got %T (%v)", status["conditions"], status)
	}
	if len(conditions) != 1 {
		t.Fatalf("expected status.conditions to have 1 element, got %d", len(conditions))
	}
	condObj, ok := conditions[0].(map[string]any)
	if !ok {
		t.Fatalf("expected conditions[0] to be a map, got %T", conditions[0])
	}
	if reason, ok := condObj["reason"].(string); !ok || reason != "Succeeded" {
		t.Errorf("expected conditions[0].reason='Succeeded', got %v", condObj["reason"])
	}
}

// TestPrintNDJSON_bareNumericIndexing exercises the bracket-free array index
// syntax ("status.conditions.0.reason"). Unlike "status.conditions[0].reason",
// this form uses no shell-special characters and therefore needs no quoting.
func TestPrintNDJSON_bareNumericIndexing(t *testing.T) {
	prList := &v1.PipelineRunList{
		Items: []v1.PipelineRun{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "pr-with-conditions"},
				Status: v1.PipelineRunStatus{
					Status: duckv1.Status{
						Conditions: duckv1.Conditions{
							{Reason: "Succeeded", Type: "Ready"},
							{Reason: "Running", Type: "InProgress"},
						},
					},
				},
			},
		},
	}

	var buf bytes.Buffer
	if err := formatted.PrintNDJSON(&buf, prList, []string{"status.conditions.0.reason"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := splitLines(buf.String())
	if len(lines) != 1 {
		t.Fatalf("expected 1 line, got %d", len(lines))
	}

	var m map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &m); err != nil {
		t.Fatalf("line is not valid JSON: %v", err)
	}

	status, ok := m["status"].(map[string]any)
	if !ok {
		t.Fatal("expected status key")
	}
	conditions, ok := status["conditions"].([]any)
	if !ok {
		t.Fatalf("expected status.conditions to be an array, got %T (%v)", status["conditions"], status)
	}
	if len(conditions) != 1 {
		t.Fatalf("expected status.conditions to have 1 element, got %d", len(conditions))
	}
	condObj, ok := conditions[0].(map[string]any)
	if !ok {
		t.Fatalf("expected conditions[0] to be a map, got %T", conditions[0])
	}
	if reason, ok := condObj["reason"].(string); !ok || reason != "Succeeded" {
		t.Errorf("expected conditions.0.reason='Succeeded', got %v", condObj["reason"])
	}
}

// TestPrintNDJSON_bareArrayIndexNoSuffix covers selecting a whole array
// element with no trailing field, in both bracket ("conditions[0]") and
// bracket-free ("conditions.0") forms — this is the case that previously
// also fell into the literal-key bug when there was no field after the index.
func TestPrintNDJSON_bareArrayIndexNoSuffix(t *testing.T) {
	prList := &v1.PipelineRunList{
		Items: []v1.PipelineRun{
			{
				ObjectMeta: metav1.ObjectMeta{Name: "pr-with-conditions"},
				Status: v1.PipelineRunStatus{
					Status: duckv1.Status{
						Conditions: duckv1.Conditions{
							{Reason: "Succeeded", Type: "Ready"},
						},
					},
				},
			},
		},
	}

	for _, field := range []string{"status.conditions[0]", "status.conditions.0"} {
		var buf bytes.Buffer
		if err := formatted.PrintNDJSON(&buf, prList, []string{field}, false); err != nil {
			t.Fatalf("field %q: unexpected error: %v", field, err)
		}

		var m map[string]any
		if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
			t.Fatalf("field %q: line is not valid JSON: %v", field, err)
		}

		status, ok := m["status"].(map[string]any)
		if !ok {
			t.Fatalf("field %q: expected status key", field)
		}
		conditions, ok := status["conditions"].([]any)
		if !ok {
			t.Fatalf("field %q: expected status.conditions to be an array, got %T (%v)", field, status["conditions"], status)
		}
		if len(conditions) != 1 {
			t.Fatalf("field %q: expected status.conditions to have 1 element, got %d", field, len(conditions))
		}
		condObj, ok := conditions[0].(map[string]any)
		if !ok || condObj["reason"] != "Succeeded" {
			t.Errorf("field %q: expected conditions[0].reason='Succeeded', got %v", field, conditions[0])
		}
	}
}

// TestPrintNDJSON_ancestorAndDescendantOverlap covers selecting a field
// together with one of its own descendants (e.g. "status" and
// "status.conditions[0].reason"). The ancestor selection already contains
// the descendant's data, so the descendant selector must be a no-op:
// the result must be identical regardless of which order the two fields
// are listed in, and the array index must never leak in as a literal map
// key (e.g. "conditions[0]") instead of indexing the array.
func TestPrintNDJSON_ancestorAndDescendantOverlap(t *testing.T) {
	newList := func() *v1.PipelineRunList {
		return &v1.PipelineRunList{
			Items: []v1.PipelineRun{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "pr-with-conditions"},
					Status: v1.PipelineRunStatus{
						Status: duckv1.Status{
							Conditions: duckv1.Conditions{
								{Reason: "Succeeded", Type: "Ready", Status: "True"},
							},
						},
					},
				},
			},
		}
	}

	cases := []struct {
		name   string
		fields []string
	}{
		{"ancestor-then-descendant-bracket", []string{"status", "status.conditions[0].reason"}},
		{"descendant-then-ancestor-bracket", []string{"status.conditions[0].reason", "status"}},
		{"ancestor-then-descendant-bare", []string{"status", "status.conditions.0.reason"}},
		{"descendant-then-ancestor-bare", []string{"status.conditions.0.reason", "status"}},
	}

	var reference string
	for _, c := range cases {
		var buf bytes.Buffer
		if err := formatted.PrintNDJSON(&buf, newList(), c.fields, false); err != nil {
			t.Fatalf("%s: unexpected error: %v", c.name, err)
		}
		out := buf.String()

		var m map[string]any
		if err := json.Unmarshal([]byte(out), &m); err != nil {
			t.Fatalf("%s: line is not valid JSON: %v", c.name, err)
		}

		status, ok := m["status"].(map[string]any)
		if !ok {
			t.Fatalf("%s: expected status key, got %v", c.name, m)
		}

		// The array index must never leak in as a literal key such as
		// "conditions[0]" sitting alongside the real "conditions" key.
		for key := range status {
			if key != "conditions" && key != "startTime" && key != "completionTime" {
				t.Errorf("%s: unexpected literal key %q in status, status=%v", c.name, key, status)
			}
		}

		conditions, ok := status["conditions"].([]any)
		if !ok {
			t.Fatalf("%s: expected status.conditions to be an array, got %T (%v)", c.name, status["conditions"], status)
		}
		if len(conditions) != 1 {
			t.Fatalf("%s: expected status.conditions to have 1 element, got %d", c.name, len(conditions))
		}
		condObj, ok := conditions[0].(map[string]any)
		if !ok || condObj["reason"] != "Succeeded" || condObj["type"] != "Ready" {
			t.Errorf("%s: expected full condition to survive the overlap, got %v", c.name, conditions[0])
		}

		if reference == "" {
			reference = out
		} else if out != reference {
			t.Errorf("%s: output differs by field order:\nreference=%s\ngot=%s", c.name, reference, out)
		}
	}
}

func TestValidateFields_empty(t *testing.T) {
	// Empty slice should pass
	if err := formatted.ValidateFields([]string{}); err != nil {
		t.Errorf("empty fields should not error: %v", err)
	}

	// All whitespace should error
	err := formatted.ValidateFields([]string{"", "  ", "\t"})
	if err == nil {
		t.Error("expected error for all-whitespace fields")
	}
	if err != nil && err.Error() != "at least one field required" {
		t.Errorf("expected 'at least one field required', got '%v'", err)
	}
}

func TestValidateFields_syntax(t *testing.T) {
	tests := []struct {
		name      string
		fields    []string
		wantError bool
		errorMsg  string
	}{
		{
			name:      "valid simple field",
			fields:    []string{"metadata.name"},
			wantError: false,
		},
		{
			name:      "valid array index",
			fields:    []string{"status.conditions[0].reason"},
			wantError: false,
		},
		{
			name:      "multiple valid fields",
			fields:    []string{"metadata.name", "status.startTime", "spec.params[1].value"},
			wantError: false,
		},
		{
			name:      "consecutive dots",
			fields:    []string{"metadata..name"},
			wantError: true,
			errorMsg:  "consecutive dots",
		},
		{
			name:      "leading dot",
			fields:    []string{".metadata.name"},
			wantError: true,
			errorMsg:  "cannot start or end with dot",
		},
		{
			name:      "trailing dot",
			fields:    []string{"metadata.name."},
			wantError: true,
			errorMsg:  "cannot start or end with dot",
		},
		{
			name:      "unclosed bracket",
			fields:    []string{"status.conditions[0"},
			wantError: true,
			errorMsg:  "unclosed bracket",
		},
		{
			name:      "empty bracket",
			fields:    []string{"status.conditions[]"},
			wantError: true,
			errorMsg:  "empty array index",
		},
		{
			name:      "non-numeric index",
			fields:    []string{"status.conditions[abc]"},
			wantError: true,
			errorMsg:  "array index must be numeric",
		},
		{
			name:      "empty field name before bracket",
			fields:    []string{"status.[0]"},
			wantError: true,
			errorMsg:  "empty field name before array index",
		},
		{
			name:      "text after closing bracket",
			fields:    []string{"status.conditions[0]suffix"},
			wantError: true,
			errorMsg:  "unexpected characters after closing bracket",
		},
		{
			name:      "unmatched closing bracket",
			fields:    []string{"status.conditions]"},
			wantError: true,
			errorMsg:  "unmatched closing bracket",
		},
		{
			name:      "reversed brackets",
			fields:    []string{"status.conditions]x[0]"},
			wantError: true,
			errorMsg:  "closing bracket before opening bracket",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := formatted.ValidateFields(tt.fields)
			if tt.wantError {
				if err == nil {
					t.Errorf("expected error containing %q, got nil", tt.errorMsg)
				} else if !strings.Contains(err.Error(), tt.errorMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
			}
		})
	}
}

// TestPrintNDJSON_showManagedFieldsDoesNotMutateCaller guards against
// clearing managedFields on the caller's actual list items: meta.EachListItem
// hands the callback a pointer into the original backing slice, so without a
// defensive copy, SetManagedFields(nil) would permanently erase the caller's
// data instead of just omitting it from this one print call.
func TestPrintNDJSON_showManagedFieldsDoesNotMutateCaller(t *testing.T) {
	newList := func() *v1.PipelineRunList {
		return &v1.PipelineRunList{
			Items: []v1.PipelineRun{
				{
					ObjectMeta: metav1.ObjectMeta{
						Name:          "pr-1",
						ManagedFields: []metav1.ManagedFieldsEntry{{Manager: "kubectl"}},
					},
				},
			},
		}
	}

	t.Run("ndjson", func(t *testing.T) {
		prList := newList()
		var buf bytes.Buffer
		if err := formatted.PrintNDJSON(&buf, prList, nil, false); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		var m map[string]any
		if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
			t.Fatalf("line is not valid JSON: %v", err)
		}
		meta, _ := m["metadata"].(map[string]any)
		if _, ok := meta["managedFields"]; ok {
			t.Errorf("expected managedFields to be omitted from output, got %v", meta)
		}

		if len(prList.Items[0].ManagedFields) != 1 {
			t.Errorf("caller's list was mutated: expected managedFields to survive on the original object, got %d entries", len(prList.Items[0].ManagedFields))
		}
	})

	t.Run("json", func(t *testing.T) {
		prList := newList()
		var buf bytes.Buffer
		if err := formatted.PrintJSON(&buf, prList, []string{"metadata.name"}, false); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if len(prList.Items[0].ManagedFields) != 1 {
			t.Errorf("caller's list was mutated: expected managedFields to survive on the original object, got %d entries", len(prList.Items[0].ManagedFields))
		}
	})
}

func TestPrintNDJSON_deduplication(t *testing.T) {
	var buf bytes.Buffer
	// Request same field multiple times
	if err := formatted.PrintNDJSON(&buf, makePRList(), []string{"metadata.name", "metadata.name", "metadata.namespace", "metadata.name"}, false); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	lines := splitLines(buf.String())
	if len(lines) != 2 {
		t.Fatalf("expected 2 lines, got %d", len(lines))
	}

	var m map[string]any
	if err := json.Unmarshal([]byte(lines[0]), &m); err != nil {
		t.Fatalf("line is not valid JSON: %v", err)
	}

	meta, ok := m["metadata"].(map[string]any)
	if !ok {
		t.Fatal("expected metadata key")
	}

	// Should have both name and namespace, each appearing only once
	if len(meta) != 2 {
		t.Errorf("expected exactly 2 fields in metadata after dedup, got %d", len(meta))
	}
}

// splitLines returns non-empty lines from s.
func splitLines(s string) []string {
	var out []string
	for _, l := range bytes.Split([]byte(s), []byte("\n")) {
		if len(l) > 0 {
			out = append(out, string(l))
		}
	}
	return out
}
