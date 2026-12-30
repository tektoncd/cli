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
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
)

func param(name, value string, more ...string) v1.Param {
	return v1.Param{Name: name, Value: *v1.NewStructuredValues(value, more...)}
}

func TestMatrixParamNames(t *testing.T) {
	spec := &v1.PipelineSpec{
		Tasks: []v1.PipelineTask{{
			Name: "plain",
		}, {
			Name:   "test",
			Params: v1.Params{param("version", "1.2")},
			Matrix: &v1.Matrix{
				Params: v1.Params{param("platform", "linux", "mac"), param("browser", "chrome", "safari")},
				Include: v1.IncludeParamsList{
					{Params: v1.Params{param("platform", "linux"), param("flags", "-race")}},
				},
			},
		}},
		Finally: []v1.PipelineTask{{
			Name:   "notify",
			Matrix: &v1.Matrix{Params: v1.Params{param("channel", "a", "b")}},
		}},
	}
	want := map[string][]string{
		"test":   {"platform", "browser", "flags"},
		"notify": {"channel"},
	}

	inStatus := &v1.PipelineRun{}
	inStatus.Status.PipelineSpec = spec
	inSpec := &v1.PipelineRun{Spec: v1.PipelineRunSpec{PipelineSpec: spec}}
	for name, pr := range map[string]*v1.PipelineRun{"status": inStatus, "spec": inSpec} {
		if d := cmp.Diff(want, matrixParamNames(pr)); d != "" {
			t.Errorf("pipeline spec in %s: %s", name, d)
		}
	}
	if got := matrixParamNames(&v1.PipelineRun{}); len(got) != 0 {
		t.Errorf("expected no names without a pipeline spec, got %v", got)
	}
}

func TestFormatMatrixParams(t *testing.T) {
	image := "registry.example.com/team/project/component"
	for _, tt := range []struct {
		name   string
		names  []string
		params v1.Params
		want   string
	}{{
		name:   "not a matrix",
		params: v1.Params{param("version", "1.2")},
	}, {
		name:   "matrix params only, in pipeline order",
		names:  []string{"platform", "browser"},
		params: v1.Params{param("browser", "chrome"), param("version", "1.2"), param("platform", "linux")},
		want:   "platform=linux, browser=chrome",
	}, {
		name:   "param of another combination",
		names:  []string{"platform", "flags"},
		params: v1.Params{param("platform", "linux")},
		want:   "platform=linux",
	}, {
		name:   "value on several lines",
		names:  []string{"script"},
		params: v1.Params{param("script", "one\n two\n")},
		want:   "script=one two",
	}, {
		name:   "long value keeps its start and end",
		names:  []string{"image"},
		params: v1.Params{param("image", image+":1.25")},
		want:   "image=registry.example.c...ject/component:1.25",
	}} {
		t.Run(tt.name, func(t *testing.T) {
			if d := cmp.Diff(tt.want, formatMatrixParams(tt.names, tt.params)); d != "" {
				t.Error(d)
			}
		})
	}
}

func TestShortenValue(t *testing.T) {
	atLimit := strings.Repeat("é", maxMatrixValueLen)
	if got := shortenValue(atLimit); got != atLimit {
		t.Errorf("value at the limit was changed to %q", got)
	}
	if got := len([]rune(shortenValue(atLimit + "é"))); got != maxMatrixValueLen {
		t.Errorf("expected %d characters, got %d", maxMatrixValueLen, got)
	}
}
