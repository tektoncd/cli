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

package formatted

import (
	"bytes"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/spf13/cobra"
	"github.com/tektoncd/cli/pkg/exitcode"
	"gotest.tools/v3/assert"
	cliopts "k8s.io/cli-runtime/pkg/genericclioptions"
	"sigs.k8s.io/yaml"
)

func TestIsStructured(t *testing.T) {
	tests := []struct {
		name   string
		format string
		want   bool
	}{
		{name: "json", format: "json", want: true},
		{name: "uppercase yaml", format: "YAML", want: true},
		{name: "unsupported format", format: "csv", want: false},
		{name: "empty", format: "", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, IsStructured(tc.format), tc.want)
		})
	}
}

func TestPrintStructuredOutput(t *testing.T) {
	tests := []struct {
		name    string
		format  string
		input   interface{}
		wantErr string
		verify  func(t *testing.T, out []byte)
	}{
		{
			name:   "json array",
			format: "json",
			input: []map[string]string{
				{"name": "foo"},
				{"name": "bar"},
			},
			verify: func(t *testing.T, out []byte) {
				var got []map[string]string
				assert.NilError(t, json.Unmarshal(out, &got))
				assert.DeepEqual(t, []map[string]string{{"name": "foo"}, {"name": "bar"}}, got)
			},
		},
		{
			name:   "yaml array",
			format: "yaml",
			input: []map[string]string{
				{"name": "foo"},
				{"name": "bar"},
			},
			verify: func(t *testing.T, out []byte) {
				var got []map[string]string
				assert.NilError(t, yaml.Unmarshal(out, &got))
				assert.DeepEqual(t, []map[string]string{{"name": "foo"}, {"name": "bar"}}, got)
			},
		},
		{
			name:   "json object",
			format: "json",
			input:  map[string]string{"name": "foo"},
			verify: func(t *testing.T, out []byte) {
				var got map[string]string
				assert.NilError(t, json.Unmarshal(out, &got))
				assert.DeepEqual(t, map[string]string{"name": "foo"}, got)
			},
		},
		{
			name:    "invalid format",
			format:  "csv",
			input:   map[string]string{"name": "foo"},
			wantErr: `invalid structured output format "csv"`,
		},
		{
			name:   "empty slice is json array",
			format: "json",
			input:  []string{},
			verify: func(t *testing.T, out []byte) {
				var got []string
				assert.NilError(t, json.Unmarshal(out, &got))
				assert.Equal(t, len(got), 0)
			},
		},
		{
			name:   "empty slice is yaml sequence",
			format: "yaml",
			input:  []string{},
			verify: func(t *testing.T, out []byte) {
				var got []string
				assert.NilError(t, yaml.Unmarshal(out, &got))
				assert.Equal(t, len(got), 0)
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := PrintStructuredOutput(&buf, tc.format, tc.input)

			if tc.wantErr != "" {
				if err == nil {
					t.Fatal("expected error for invalid output format")
				}
				assert.ErrorContains(t, err, tc.wantErr)
				return
			}

			assert.NilError(t, err)
			tc.verify(t, buf.Bytes())
		})
	}
}

func TestNewCancelResult(t *testing.T) {
	got := NewCancelResult("TaskRun", "foo", "ns", "")
	want := CancelResult{
		Cancelled: []CancelItem{{
			Kind:            "TaskRun",
			Name:            "foo",
			Namespace:       "ns",
			RequestedStatus: CancelledStatus,
		}},
	}
	assert.DeepEqual(t, want, got)
}

func TestNormalizeOutput(t *testing.T) {
	tests := []struct {
		name   string
		format string
		want   string
	}{
		{name: "trims and lowercases json", format: " JSON ", want: "json"},
		{name: "lowercases yaml", format: "YAML", want: "yaml"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, NormalizeOutput(tc.format), tc.want)
		})
	}
}

func TestResolveListOutput(t *testing.T) {
	newCmd := func(output string) *cobra.Command {
		c := &cobra.Command{Use: "list"}
		c.Flags().StringP("output", "o", "", "")
		if output != "" {
			assert.NilError(t, c.Flags().Set("output", output))
		}
		return c
	}

	tests := []struct {
		name       string
		output     string
		fields     []string
		wantOutput string
		wantErr    string
	}{
		{name: "no output, no fields", output: "", fields: nil, wantOutput: ""},
		{name: "lowercase json", output: "json", fields: nil, wantOutput: "json"},
		{name: "uppercase json is normalized", output: "JSON", fields: nil, wantOutput: "json"},
		{name: "uppercase ndjson is normalized", output: "NDJSON", fields: nil, wantOutput: "ndjson"},
		{name: "fields with lowercase json", output: "json", fields: []string{"metadata.name"}, wantOutput: "json"},
		{name: "fields with uppercase json", output: "JSON", fields: []string{"metadata.name"}, wantOutput: "json"},
		{name: "fields with ndjson", output: "ndjson", fields: []string{"metadata.name"}, wantOutput: "ndjson"},
		{
			name:    "fields without json or ndjson",
			output:  "yaml",
			fields:  []string{"metadata.name"},
			wantErr: "--fields is only supported with --output json or --output ndjson",
		},
		{
			name:    "invalid field syntax",
			output:  "json",
			fields:  []string{"metadata..name"},
			wantErr: `invalid field "metadata..name"`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ResolveListOutput(newCmd(tc.output), tc.fields)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("expected an error containing %q, got nil", tc.wantErr)
				}
				assert.ErrorContains(t, err, tc.wantErr)
				if code := exitcode.CodeFrom(err); code != exitcode.InvalidInput {
					t.Errorf("CodeFrom(err) = %d, want %d", code, exitcode.InvalidInput)
				}
				return
			}
			assert.NilError(t, err)
			assert.Equal(t, got, tc.wantOutput)
		})
	}
}

func TestWrapPrinterError(t *testing.T) {
	t.Run("non-printer error is returned unchanged", func(t *testing.T) {
		original := fmt.Errorf("boom")
		assert.Equal(t, WrapPrinterError(original), error(original))
	})

	t.Run("adds ndjson to the allowed formats list", func(t *testing.T) {
		format := "ndjsonx"
		err := cliopts.NoCompatiblePrinterError{
			OutputFormat:   &format,
			AllowedFormats: []string{"yaml", "json", "name"},
		}

		got := WrapPrinterError(err)
		if got == nil {
			t.Fatal("expected an error, got nil")
		}
		wantMsg := `unable to match a printer suitable for the output format "ndjsonx", allowed formats are: json,name,ndjson,yaml`
		assert.Equal(t, got.Error(), wantMsg)
		if code := exitcode.CodeFrom(got); code != exitcode.InvalidInput {
			t.Errorf("CodeFrom(err) = %d, want %d", code, exitcode.InvalidInput)
		}
	})

	t.Run("nil output format", func(t *testing.T) {
		err := cliopts.NoCompatiblePrinterError{AllowedFormats: []string{"json"}}
		got := WrapPrinterError(err)
		assert.ErrorContains(t, got, `""`)
		assert.ErrorContains(t, got, "ndjson")
	})
}

func TestNewDeleteResult(t *testing.T) {
	t.Run("with names", func(t *testing.T) {
		got := NewDeleteResult([]string{"foo", "bar"})
		want := DeleteResult{Deleted: []string{"foo", "bar"}}
		assert.DeepEqual(t, want, got)
	})

	t.Run("nil becomes empty slice", func(t *testing.T) {
		got := NewDeleteResult(nil)
		assert.Assert(t, got.Deleted != nil)
		assert.Equal(t, len(got.Deleted), 0)
	})
}
