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

package artifact

import (
	"testing"

	pipelinepkg "github.com/tektoncd/pipeline/pkg/apis/pipeline"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	"gotest.tools/v3/assert"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestItemsFromTaskRun_DeclaredTypes(t *testing.T) {
	tr := &v1.TaskRun{
		ObjectMeta: metav1.ObjectMeta{Name: "build-image"},
		Status: v1.TaskRunStatus{
			TaskRunStatusFields: v1.TaskRunStatusFields{
				TaskSpec: &v1.TaskSpec{
					Artifacts: &v1.ArtifactDeclarations{
						Outputs: []v1.ArtifactDeclaration{
							{Name: "images", Type: v1.ArtifactTypeContent, MediaType: "application/json"},
							{Name: "built-image", Type: v1.ArtifactTypeReference},
						},
					},
				},
				Artifacts: &v1.Artifacts{
					Outputs: []v1.Artifact{
						{
							Name:    "images",
							Subject: false,
							Values:  []v1.ArtifactValue{{Size: 256, Uri: "data:application/json;base64,e30="}},
						},
						{
							Name:    "built-image",
							Subject: true,
							Values: []v1.ArtifactValue{{
								Digest: map[v1.Algorithm]string{"sha256": "abc123"},
								Uri:    "gcr.io/foo/bar@sha256:abc123",
							}},
						},
					},
				},
			},
		},
	}

	items := itemsFromTaskRun(tr, "build-image")
	assert.Equal(t, len(items), 2)

	// Output order is preserved as recorded on the TaskRun, not re-sorted.
	assert.Equal(t, items[0].Name, "images")
	assert.Equal(t, items[0].Type, TypeContent)
	assert.Equal(t, items[0].Subject, false)
	assert.Equal(t, items[0].SizeBytes, int64(256))
	assert.Equal(t, items[0].MediaType, "application/json")

	assert.Equal(t, items[1].Name, "built-image")
	assert.Equal(t, items[1].Type, TypeReference)
	assert.Equal(t, items[1].Subject, true)
	assert.Equal(t, items[1].SizeBytes, int64(0))
	assert.Equal(t, items[1].Digest, "sha256:abc123")
}

func TestItemsFromTaskRun_NoDeclarationFallsBackToValueShape(t *testing.T) {
	tr := &v1.TaskRun{
		ObjectMeta: metav1.ObjectMeta{Name: "run-tests"},
		Status: v1.TaskRunStatus{
			TaskRunStatusFields: v1.TaskRunStatusFields{
				Artifacts: &v1.Artifacts{
					Outputs: []v1.Artifact{
						{
							Name:   "coverage",
							Values: []v1.ArtifactValue{{Size: 1100, Ref: &v1.ArtifactStorageRef{ContentType: "text/plain"}}},
						},
						{
							Name:   "source-ref",
							Values: []v1.ArtifactValue{{Digest: map[v1.Algorithm]string{"sha256": "deadbeef"}, Uri: "git+https://example.com/repo"}},
						},
					},
				},
			},
		},
	}

	items := itemsFromTaskRun(tr, "run-tests")
	assert.Equal(t, len(items), 2)

	assert.Equal(t, items[0].Name, "coverage")
	assert.Equal(t, items[0].Type, TypeContent)
	assert.Equal(t, items[0].MediaType, "text/plain")

	assert.Equal(t, items[1].Name, "source-ref")
	assert.Equal(t, items[1].Type, TypeReference)
}

func TestItemsFromTaskRun_NilArtifacts(t *testing.T) {
	tr := &v1.TaskRun{ObjectMeta: metav1.ObjectMeta{Name: "no-artifacts"}}
	assert.Equal(t, len(itemsFromTaskRun(tr, "no-artifacts")), 0)
}

func TestTaskNameForTaskRun(t *testing.T) {
	withLabel := &v1.TaskRun{ObjectMeta: metav1.ObjectMeta{
		Name:   "pr-build-image",
		Labels: map[string]string{pipelinepkg.PipelineTaskLabelKey: "build-image"},
	}}
	assert.Equal(t, taskNameForTaskRun(withLabel), "build-image")

	withRef := &v1.TaskRun{
		ObjectMeta: metav1.ObjectMeta{Name: "tr-1"},
		Spec:       v1.TaskRunSpec{TaskRef: &v1.TaskRef{Name: "git-clone"}},
	}
	assert.Equal(t, taskNameForTaskRun(withRef), "git-clone")

	bare := &v1.TaskRun{ObjectMeta: metav1.ObjectMeta{Name: "standalone"}}
	assert.Equal(t, taskNameForTaskRun(bare), "standalone")
}

func TestFilterByType(t *testing.T) {
	items := []Item{{Name: "a", Type: TypeContent}, {Name: "b", Type: TypeReference}}

	assert.Equal(t, len(FilterByType(items, "")), 2)
	assert.Equal(t, len(FilterByType(items, TypeContent)), 1)
	assert.Equal(t, FilterByType(items, TypeContent)[0].Name, "a")
	assert.Equal(t, len(FilterByType(items, TypeReference)), 1)
}
