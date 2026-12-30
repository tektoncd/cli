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

	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
)

// maxMatrixValueLen is the longest param value, in characters, shown in full in
// the log prefix.
const maxMatrixValueLen = 40

// matrixParamNames returns the names of the matrix params of each pipeline task
// that has a matrix, in the order the pipeline lists them.
func matrixParamNames(pr *v1.PipelineRun) map[string][]string {
	spec := pr.Status.PipelineSpec
	if spec == nil {
		spec = pr.Spec.PipelineSpec
	}
	if spec == nil {
		return nil
	}

	names := map[string][]string{}
	for _, tasks := range [][]v1.PipelineTask{spec.Tasks, spec.Finally} {
		for _, task := range tasks {
			if task.Matrix == nil {
				continue
			}
			seen := map[string]bool{}
			add := func(params v1.Params) {
				for _, p := range params {
					if !seen[p.Name] {
						seen[p.Name] = true
						names[task.Name] = append(names[task.Name], p.Name)
					}
				}
			}
			add(task.Matrix.Params)
			for _, include := range task.Matrix.Include {
				add(include.Params)
			}
		}
	}
	return names
}

// formatMatrixParams returns the values the TaskRun got for the named params,
// e.g. "platform=linux, browser=chrome". Params the TaskRun does not have are
// left out, as an include can set a param for some combinations only.
func formatMatrixParams(names []string, params v1.Params) string {
	values := map[string]string{}
	for _, p := range params {
		values[p.Name] = p.Value.StringVal
	}

	formatted := []string{}
	for _, name := range names {
		if value, ok := values[name]; ok {
			formatted = append(formatted, name+"="+shortenValue(value))
		}
	}
	return strings.Join(formatted, ", ")
}

// shortenValue keeps a value on one line and cuts the middle out of a long one.
// Values such as image references often differ only at the end.
func shortenValue(value string) string {
	const ellipsis = "..."

	runes := []rune(strings.Join(strings.Fields(value), " "))
	if len(runes) <= maxMatrixValueLen {
		return string(runes)
	}
	keep := maxMatrixValueLen - len(ellipsis)
	head := keep / 2
	tail := keep - head
	return string(runes[:head]) + ellipsis + string(runes[len(runes)-tail:])
}
