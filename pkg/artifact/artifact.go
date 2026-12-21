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

// Package artifact fetches and shapes the artifacts recorded on TaskRuns and
// PipelineRuns (TEP-0192/0193) for the `tkn artifact` command group.
package artifact

import (
	"fmt"
	"sort"

	"github.com/tektoncd/cli/pkg/actions"
	"github.com/tektoncd/cli/pkg/cli"
	prsort "github.com/tektoncd/cli/pkg/pipelinerun/sort"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var (
	pipelineRunGroupResource = schema.GroupVersionResource{Group: "tekton.dev", Resource: "pipelineruns"}
	taskRunGroupResource     = schema.GroupVersionResource{Group: "tekton.dev", Resource: "taskruns"}
)

// Type values mirror v1.ArtifactType, re-exported so callers outside the
// vendored pipeline API (flag validation, filtering) don't need that import.
const (
	TypeContent   = string(v1.ArtifactTypeContent)
	TypeReference = string(v1.ArtifactTypeReference)
)

// Item is one artifact prepared for listing: an Artifact value flattened
// with the producing Task name and its declared type/media type.
type Item struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Task        string `json:"task,omitempty"`
	Subject     bool   `json:"subject,omitempty"`
	SizeBytes   int64  `json:"sizeBytes,omitempty"`
	MediaType   string `json:"mediaType,omitempty"`
	Digest      string `json:"digest,omitempty"`
	URI         string `json:"uri,omitempty"`
	Location    string `json:"location,omitempty"`
	PipelineRun string `json:"pipelineRun,omitempty"`
	Namespace   string `json:"namespace,omitempty"`
}

// ListForTaskRun returns the artifacts produced by a single TaskRun. An
// empty ns searches every namespace for a TaskRun named trName.
func ListForTaskRun(c *cli.Clients, trName, ns string) ([]Item, error) {
	tr, err := getTaskRun(c, trName, ns)
	if err != nil {
		return nil, fmt.Errorf("failed to get TaskRun %q: %w", trName, err)
	}
	return itemsFromTaskRun(tr, taskNameForTaskRun(tr)), nil
}

// ListForPipelineRun returns the artifacts produced by every TaskRun that
// ran as part of a PipelineRun. An empty ns searches every namespace for a
// PipelineRun named prName; its child TaskRuns are then looked up in the
// namespace where that PipelineRun was found.
func ListForPipelineRun(c *cli.Clients, prName, ns string) ([]Item, error) {
	pr, err := getPipelineRun(c, prName, ns)
	if err != nil {
		return nil, fmt.Errorf("failed to get PipelineRun %q: %w", prName, err)
	}
	return itemsFromPipelineRun(c, pr)
}

// ListForAllPipelineRuns returns the artifacts produced by every PipelineRun
// in ns, or in every namespace when ns is empty. Each item is tagged with
// the PipelineRun (and, across namespaces, the namespace) that produced it.
func ListForAllPipelineRuns(c *cli.Clients, ns string) ([]Item, error) {
	var prs v1.PipelineRunList
	if err := actions.ListV1(pipelineRunGroupResource, c, metav1.ListOptions{}, ns, &prs); err != nil {
		return nil, err
	}

	if ns == "" {
		prsort.SortByNamespace(prs.Items)
	} else {
		prsort.SortByStartTime(prs.Items)
	}

	var items []Item
	for i := range prs.Items {
		pr := &prs.Items[i]
		prItems, err := itemsFromPipelineRun(c, pr)
		if err != nil {
			return nil, fmt.Errorf("failed to get artifacts for PipelineRun %q: %w", pr.Name, err)
		}
		for j := range prItems {
			prItems[j].PipelineRun = pr.Name
			prItems[j].Namespace = pr.Namespace
		}
		items = append(items, prItems...)
	}
	return items, nil
}

// itemsFromPipelineRun collects the artifacts of every child TaskRun of an
// already-fetched PipelineRun.
func itemsFromPipelineRun(c *cli.Clients, pr *v1.PipelineRun) ([]Item, error) {
	var items []Item
	for _, child := range pr.Status.ChildReferences {
		if child.Kind != "" && child.Kind != "TaskRun" {
			continue
		}
		tr, err := getTaskRun(c, child.Name, pr.Namespace)
		if err != nil {
			return nil, fmt.Errorf("failed to get TaskRun %q for PipelineRun %q: %w", child.Name, pr.Name, err)
		}
		task := child.PipelineTaskName
		if task == "" {
			task = taskNameForTaskRun(tr)
		}
		items = append(items, itemsFromTaskRun(tr, task)...)
	}
	return items, nil
}

// FilterByType keeps only the items of the given artifact type. An empty
// artifactType is a no-op.
func FilterByType(items []Item, artifactType string) []Item {
	if artifactType == "" {
		return items
	}
	filtered := make([]Item, 0, len(items))
	for _, item := range items {
		if item.Type == artifactType {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

// getTaskRun fetches the named TaskRun. An empty ns searches every
// namespace for a TaskRun named name.
func getTaskRun(c *cli.Clients, name, ns string) (*v1.TaskRun, error) {
	if ns == "" {
		var list v1.TaskRunList
		if err := actions.ListV1(taskRunGroupResource, c, nameFieldSelector(name), "", &list); err != nil {
			return nil, err
		}
		var matches []v1.TaskRun
		var namespaces []string
		for _, tr := range list.Items {
			if tr.Name == name {
				matches = append(matches, tr)
				namespaces = append(namespaces, tr.Namespace)
			}
		}
		if err := singleMatch(name, "TaskRun", namespaces); err != nil {
			return nil, err
		}
		return &matches[0], nil
	}
	var tr v1.TaskRun
	if err := actions.GetV1(taskRunGroupResource, c, name, ns, metav1.GetOptions{}, &tr); err != nil {
		return nil, err
	}
	return &tr, nil
}

// getPipelineRun fetches the named PipelineRun. An empty ns searches every
// namespace for a PipelineRun named name.
func getPipelineRun(c *cli.Clients, name, ns string) (*v1.PipelineRun, error) {
	if ns == "" {
		var list v1.PipelineRunList
		if err := actions.ListV1(pipelineRunGroupResource, c, nameFieldSelector(name), "", &list); err != nil {
			return nil, err
		}
		var matches []v1.PipelineRun
		var namespaces []string
		for _, pr := range list.Items {
			if pr.Name == name {
				matches = append(matches, pr)
				namespaces = append(namespaces, pr.Namespace)
			}
		}
		if err := singleMatch(name, "PipelineRun", namespaces); err != nil {
			return nil, err
		}
		return &matches[0], nil
	}
	var pr v1.PipelineRun
	if err := actions.GetV1(pipelineRunGroupResource, c, name, ns, metav1.GetOptions{}, &pr); err != nil {
		return nil, err
	}
	return &pr, nil
}

// nameFieldSelector asks the server to filter by name server-side; callers
// still re-check Name on the results since not every backend (e.g. the fake
// clientset used in tests) honors field selectors.
func nameFieldSelector(name string) metav1.ListOptions {
	return metav1.ListOptions{FieldSelector: fields.OneTermEqualSelector("metadata.name", name).String()}
}

// singleMatch errors unless a cross-namespace name lookup found exactly one
// match, listing the candidate namespaces when it is ambiguous.
func singleMatch(name, kind string, namespaces []string) error {
	switch len(namespaces) {
	case 0:
		return fmt.Errorf("no %s named %q found in any namespace", kind, name)
	case 1:
		return nil
	default:
		return fmt.Errorf("found %d %ss named %q across namespaces %v; use --namespace to disambiguate", len(namespaces), kind, name, namespaces)
	}
}

// taskNameForTaskRun picks the best available name for the Task that
// produced a TaskRun: the owning PipelineTask label, falling back to the
// referenced Task name, and finally the TaskRun's own name.
func taskNameForTaskRun(tr *v1.TaskRun) string {
	if name := tr.Labels[pipeline.PipelineTaskLabelKey]; name != "" {
		return name
	}
	if tr.Spec.TaskRef != nil && tr.Spec.TaskRef.Name != "" {
		return tr.Spec.TaskRef.Name
	}
	return tr.Name
}

func itemsFromTaskRun(tr *v1.TaskRun, task string) []Item {
	if tr.Status.Artifacts == nil {
		return nil
	}
	decls := artifactDeclarationsByName(tr.Status.TaskSpec)

	items := make([]Item, 0, len(tr.Status.Artifacts.Outputs))
	for _, a := range tr.Status.Artifacts.Outputs {
		items = append(items, itemFromArtifact(a, task, decls))
	}
	return items
}

func artifactDeclarationsByName(ts *v1.TaskSpec) map[string]v1.ArtifactDeclaration {
	decls := map[string]v1.ArtifactDeclaration{}
	if ts == nil || ts.Artifacts == nil {
		return decls
	}
	for _, d := range ts.Artifacts.Outputs {
		decls[d.Name] = d
	}
	for _, d := range ts.Artifacts.Inputs {
		if _, ok := decls[d.Name]; !ok {
			decls[d.Name] = d
		}
	}
	return decls
}

// itemFromArtifact flattens a status Artifact into a display Item. The type
// and media type come from the matching declaration on the TaskRun's
// snapshotted TaskSpec when available (an empty declared type defaults to
// "content", per the artifact spec). When no declaration can be found —
// e.g. the TaskSpec snapshot was pruned — the type is inferred from the
// value's shape: a stored Ref or inlined content means Tekton managed the
// content, otherwise it is a bare digest/URI reference.
func itemFromArtifact(a v1.Artifact, task string, decls map[string]v1.ArtifactDeclaration) Item {
	item := Item{
		Name:    a.Name,
		Task:    task,
		Subject: a.Subject,
	}

	decl, hasDecl := decls[a.Name]
	if hasDecl {
		item.Type = string(decl.Type)
		item.MediaType = decl.MediaType
	}
	if item.Type == "" {
		item.Type = TypeContent
	}

	var size int64
	hasStoredContent := false
	for _, v := range a.Values {
		size += v.Size
		if item.URI == "" {
			item.URI = v.Uri
		}
		if item.MediaType == "" && v.Ref != nil {
			item.MediaType = v.Ref.ContentType
		}
		if item.Digest == "" {
			item.Digest = primaryDigest(v.Digest)
		}
		if item.Location == "" {
			switch {
			case v.Ref != nil && v.Ref.Location != "":
				item.Location = v.Ref.Location
			case v.Uri != "":
				item.Location = v.Uri
			}
		}
		if v.Ref != nil || v.Inline != "" {
			hasStoredContent = true
		}
	}
	item.SizeBytes = size

	if !hasDecl && !hasStoredContent {
		item.Type = TypeReference
	}

	return item
}

// primaryDigest picks a deterministic "algo:hex" digest string out of a
// value's digest map, preferring sha256 when present.
func primaryDigest(digest map[v1.Algorithm]string) string {
	if len(digest) == 0 {
		return ""
	}
	if v, ok := digest["sha256"]; ok {
		return "sha256:" + v
	}
	algos := make([]string, 0, len(digest))
	for algo := range digest {
		algos = append(algos, string(algo))
	}
	sort.Strings(algos)
	return algos[0] + ":" + digest[v1.Algorithm(algos[0])]
}
