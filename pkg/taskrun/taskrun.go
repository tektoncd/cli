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

package taskrun

import (
	"sort"

	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

type Run struct {
	Name           string
	DisplayName    string
	Task           string
	Retries        int
	StartTime      *metav1.Time
	CompletionTime *metav1.Time
}

type Runs []Run

func (r Runs) Len() int {
	return len(r)
}

func (r Runs) Less(i, j int) bool {
	if r[i].CompletionTime != nil && r[j].CompletionTime != nil {
		return r[i].CompletionTime.Before(r[j].CompletionTime)
	}
	return r[i].StartTime.Before(r[j].StartTime)
}

func (r Runs) Swap(i, j int) {
	r[i], r[j] = r[j], r[i]
}

func IsFiltered(tr Run, allowed []string) bool {
	trs := []Run{tr}
	return len(Filter(trs, allowed)) == 0
}

func HasScheduled(trs *v1.PipelineRunTaskRunStatus) bool {
	if trs.Status != nil {
		return trs.Status.PodName != ""
	}
	return false
}

func Filter(trs []Run, ts []string) []Run {
	if len(ts) == 0 {
		return trs
	}

	filter := map[string]bool{}
	for _, t := range ts {
		filter[t] = true
	}

	filtered := []Run{}
	for _, tr := range trs {
		if filter[tr.Task] {
			filtered = append(filtered, tr)
		}
	}

	return filtered
}

func FilterByStatus(trs []Run, trsMap map[string]*v1.PipelineRunTaskRunStatus, failed bool) []Run {
	if !failed {
		return trs
	}
	filtered := []Run{}
	for _, tr := range trs {
		if status, ok := trsMap[tr.Name]; ok {
			if status.Status != nil &&
				len(status.Status.Conditions) > 0 &&
				status.Status.Conditions[0].Status == corev1.ConditionFalse {
				filtered = append(filtered, tr)
			}
		}
	}
	return filtered
}

func SortTasksBySpecOrder(pipelineTasks []v1.PipelineTask, pipelinesTaskRuns map[string]*v1.PipelineRunTaskRunStatus) []Run {
	// A pipeline task can have several TaskRuns, e.g. one per combination of a
	// matrix, so keep all of them instead of one per task name.
	trNames := map[string][]string{}
	for name, t := range pipelinesTaskRuns {
		trNames[t.PipelineTaskName] = append(trNames[t.PipelineTaskName], name)
	}
	trs := Runs{}

	for _, ts := range pipelineTasks {
		names := trNames[ts.Name]
		// map iteration order is random, sort so runs that tie on time keep a stable order.
		// Matrix TaskRuns share a prefix and end in their combination index, so shorter
		// names go first to keep -2 ahead of -10.
		sort.Slice(names, func(i, j int) bool {
			if len(names[i]) != len(names[j]) {
				return len(names[i]) < len(names[j])
			}
			return names[i] < names[j]
		})
		for _, n := range names {
			var startTime, completionTime *metav1.Time
			if status := pipelinesTaskRuns[n].Status; status != nil {
				startTime = status.StartTime
				completionTime = status.CompletionTime
			}
			trs = append(trs, Run{
				Task:           ts.Name,
				Name:           n,
				DisplayName:    ts.DisplayName,
				Retries:        ts.Retries,
				StartTime:      startTime,
				CompletionTime: completionTime,
			})
		}
	}
	sort.Stable(trs)
	return trs
}
