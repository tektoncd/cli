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
	"fmt"
	"strings"
	"testing"

	"github.com/tektoncd/cli/pkg/test"
	cb "github.com/tektoncd/cli/pkg/test/builder"
	testDynamic "github.com/tektoncd/cli/pkg/test/dynamic"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	pipelinetest "github.com/tektoncd/pipeline/test"
	"gotest.tools/v3/assert"
	"gotest.tools/v3/golden"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

const version = "v1"

func gitCloneTaskRun() *v1.TaskRun {
	return &v1.TaskRun{
		ObjectMeta: metav1.ObjectMeta{Name: "build-and-test-pb4n4-git-clone", Namespace: "foo"},
		Status: v1.TaskRunStatus{
			TaskRunStatusFields: v1.TaskRunStatusFields{
				Artifacts: &v1.Artifacts{
					Outputs: []v1.Artifact{
						{
							Name:   "source",
							Values: []v1.ArtifactValue{{Size: 113 * 1024, Ref: &v1.ArtifactStorageRef{ContentType: "application/json", Location: "oci://registry.local/source@sha256:def456"}}},
						},
					},
				},
			},
		},
	}
}

func buildImageTaskRun() *v1.TaskRun {
	return &v1.TaskRun{
		ObjectMeta: metav1.ObjectMeta{Name: "build-and-test-pb4n4-build-image", Namespace: "foo"},
		Status: v1.TaskRunStatus{
			TaskRunStatusFields: v1.TaskRunStatusFields{
				TaskSpec: &v1.TaskSpec{
					Artifacts: &v1.ArtifactDeclarations{
						Outputs: []v1.ArtifactDeclaration{
							{Name: "built-image", Type: v1.ArtifactTypeReference, Subject: true},
							{Name: "images", Type: v1.ArtifactTypeContent, MediaType: "application/json"},
						},
					},
				},
				Artifacts: &v1.Artifacts{
					Outputs: []v1.Artifact{
						{
							Name:    "built-image",
							Subject: true,
							Values: []v1.ArtifactValue{{
								Digest: map[v1.Algorithm]string{"sha256": "abc123"},
								Uri:    "gcr.io/foo/bar@sha256:abc123",
							}},
						},
						{
							Name:   "images",
							Values: []v1.ArtifactValue{{Size: 256, Ref: &v1.ArtifactStorageRef{ContentType: "application/json"}}},
						},
					},
				},
			},
		},
	}
}

func runTestsTaskRun() *v1.TaskRun {
	return &v1.TaskRun{
		ObjectMeta: metav1.ObjectMeta{Name: "build-and-test-pb4n4-run-tests", Namespace: "foo"},
		Status: v1.TaskRunStatus{
			TaskRunStatusFields: v1.TaskRunStatusFields{
				Artifacts: &v1.Artifacts{
					Outputs: []v1.Artifact{
						{
							Name:   "test-results",
							Values: []v1.ArtifactValue{{Size: 4301, Ref: &v1.ArtifactStorageRef{ContentType: "application/xml"}}},
						},
						{
							Name:   "coverage",
							Values: []v1.ArtifactValue{{Size: 1126, Ref: &v1.ArtifactStorageRef{ContentType: "text/plain"}}},
						},
					},
				},
			},
		},
	}
}

func buildAndTestPipelineRun() *v1.PipelineRun {
	return &v1.PipelineRun{
		ObjectMeta: metav1.ObjectMeta{Name: "build-and-test-pb4n4", Namespace: "foo"},
		Status: v1.PipelineRunStatus{
			PipelineRunStatusFields: v1.PipelineRunStatusFields{
				ChildReferences: []v1.ChildStatusReference{
					{TypeMeta: runtime.TypeMeta{Kind: "TaskRun"}, Name: "build-and-test-pb4n4-git-clone", PipelineTaskName: "git-clone"},
					{TypeMeta: runtime.TypeMeta{Kind: "TaskRun"}, Name: "build-and-test-pb4n4-build-image", PipelineTaskName: "build-image"},
					{TypeMeta: runtime.TypeMeta{Kind: "TaskRun"}, Name: "build-and-test-pb4n4-run-tests", PipelineTaskName: "run-tests"},
				},
			},
		},
	}
}

func seedClients(t *testing.T, pr *v1.PipelineRun, trs []*v1.TaskRun, ns string) *test.Params {
	t.Helper()
	cs, _ := test.SeedTestData(t, pipelinetest.Data{Namespaces: []*corev1.Namespace{{ObjectMeta: metav1.ObjectMeta{Name: ns}}}})
	cs.Pipeline.Resources = cb.APIResourceList(version, []string{"pipelinerun", "taskrun"})

	var objs []runtime.Object
	if pr != nil {
		objs = append(objs, cb.UnstructuredPR(pr, version))
	}
	for _, tr := range trs {
		objs = append(objs, cb.UnstructuredTR(tr, version))
	}

	tdc := testDynamic.Options{}
	dc, err := tdc.Client(objs...)
	assert.NilError(t, err)

	p := &test.Params{Tekton: cs.Pipeline, Kube: cs.Kube, Dynamic: dc}
	p.SetNamespace(ns)
	return p
}

func TestArtifactList_PipelineRunTable(t *testing.T) {
	p := seedClients(t, buildAndTestPipelineRun(), []*v1.TaskRun{gitCloneTaskRun(), buildImageTaskRun(), runTestsTaskRun()}, "foo")

	out, err := test.ExecuteCommand(Command(p), "list", "--pipelinerun", "build-and-test-pb4n4")
	assert.NilError(t, err)
	golden.Assert(t, out, "list-pipelinerun-table.golden")
}

func TestArtifactList_TaskRunTable(t *testing.T) {
	p := seedClients(t, nil, []*v1.TaskRun{gitCloneTaskRun()}, "foo")

	out, err := test.ExecuteCommand(Command(p), "list", "--taskrun", "build-and-test-pb4n4-git-clone")
	assert.NilError(t, err)
	golden.Assert(t, out, "list-taskrun-table.golden")
}

func TestArtifactList_FilterByType(t *testing.T) {
	p := seedClients(t, buildAndTestPipelineRun(), []*v1.TaskRun{gitCloneTaskRun(), buildImageTaskRun(), runTestsTaskRun()}, "foo")

	out, err := test.ExecuteCommand(Command(p), "list", "--pipelinerun", "build-and-test-pb4n4", "--type", "reference")
	assert.NilError(t, err)
	golden.Assert(t, out, "list-pipelinerun-type-reference.golden")
}

func TestArtifactList_NoHeaders(t *testing.T) {
	p := seedClients(t, nil, []*v1.TaskRun{gitCloneTaskRun()}, "foo")

	out, err := test.ExecuteCommand(Command(p), "list", "--taskrun", "build-and-test-pb4n4-git-clone", "--no-headers")
	assert.NilError(t, err)
	golden.Assert(t, out, "list-taskrun-no-headers.golden")
}

func TestArtifactList_OutputJSON(t *testing.T) {
	p := seedClients(t, buildAndTestPipelineRun(), []*v1.TaskRun{gitCloneTaskRun(), buildImageTaskRun(), runTestsTaskRun()}, "foo")

	out, err := test.ExecuteCommand(Command(p), "list", "--pipelinerun", "build-and-test-pb4n4", "-o", "json")
	assert.NilError(t, err)
	golden.Assert(t, out, "list-pipelinerun-output-json.golden")
}

func TestArtifactList_OutputNDJSON(t *testing.T) {
	p := seedClients(t, buildAndTestPipelineRun(), []*v1.TaskRun{gitCloneTaskRun(), buildImageTaskRun(), runTestsTaskRun()}, "foo")

	out, err := test.ExecuteCommand(Command(p), "list", "--pipelinerun", "build-and-test-pb4n4", "-o", "ndjson")
	assert.NilError(t, err)
	golden.Assert(t, out, "list-pipelinerun-output-ndjson.golden")

	lines := strings.Split(strings.TrimRight(out, "\n"), "\n")
	lines = lines[1:] // drop the leading experimental-command warning line
	assert.Equal(t, len(lines), 5)
	for _, line := range lines {
		assert.Assert(t, strings.HasPrefix(line, "{") && strings.HasSuffix(line, "}"), line)
	}
}

func TestArtifactList_NoArtifactsFound(t *testing.T) {
	tr := &v1.TaskRun{ObjectMeta: metav1.ObjectMeta{Name: "empty", Namespace: "foo"}}
	p := seedClients(t, nil, []*v1.TaskRun{tr}, "foo")

	out, err := test.ExecuteCommand(Command(p), "list", "--taskrun", "empty")
	assert.NilError(t, err)
	assert.Assert(t, strings.Contains(out, "No artifacts found\n"), out)
}

func TestArtifactList_RejectsBothSources(t *testing.T) {
	p := seedClients(t, nil, nil, "foo")

	_, err := test.ExecuteCommand(Command(p), "list", "--pipelinerun", "a", "--taskrun", "b")
	assert.ErrorContains(t, err, "cannot specify both --pipelinerun and --taskrun")
}

func TestArtifactList_DefaultsToAllPipelineRuns(t *testing.T) {
	p := seedClients(t, buildAndTestPipelineRun(), []*v1.TaskRun{gitCloneTaskRun(), buildImageTaskRun(), runTestsTaskRun()}, "foo")

	out, err := test.ExecuteCommand(Command(p), "list")
	assert.NilError(t, err)
	golden.Assert(t, out, "list-all-pipelineruns-table.golden")
}

func TestArtifactList_DefaultsToAllPipelineRuns_NoneInNamespace(t *testing.T) {
	p := seedClients(t, nil, nil, "foo")

	out, err := test.ExecuteCommand(Command(p), "list")
	assert.NilError(t, err)
	assert.Assert(t, strings.Contains(out, "No artifacts found\n"), out)
}

func TestArtifactList_InvalidType(t *testing.T) {
	p := seedClients(t, nil, nil, "foo")

	_, err := test.ExecuteCommand(Command(p), "list", "--taskrun", "foo", "--type", "bogus")
	assert.ErrorContains(t, err, `invalid --type "bogus"`)
}

func TestArtifactList_InvalidOutput(t *testing.T) {
	p := seedClients(t, nil, []*v1.TaskRun{gitCloneTaskRun()}, "foo")

	_, err := test.ExecuteCommand(Command(p), "list", "--taskrun", "build-and-test-pb4n4-git-clone", "-o", "yaml")
	assert.ErrorContains(t, err, `invalid --output "yaml"`)
}

func TestArtifactList_TaskRunNotFound(t *testing.T) {
	p := seedClients(t, nil, nil, "foo")

	_, err := test.ExecuteCommand(Command(p), "list", "--taskrun", "missing")
	assert.ErrorContains(t, err, fmt.Sprintf("failed to get TaskRun %q", "missing"))
}

// seedCrossNamespaceClients seeds the dynamic client with objects that may
// live in namespaces other than the Params' own default namespace, to
// exercise --namespace/--all-namespaces resolution.
func seedCrossNamespaceClients(t *testing.T, defaultNS string, objs ...runtime.Object) *test.Params {
	t.Helper()
	cs, _ := test.SeedTestData(t, pipelinetest.Data{Namespaces: []*corev1.Namespace{{ObjectMeta: metav1.ObjectMeta{Name: defaultNS}}}})
	cs.Pipeline.Resources = cb.APIResourceList(version, []string{"pipelinerun", "taskrun"})

	tdc := testDynamic.Options{}
	dc, err := tdc.Client(objs...)
	assert.NilError(t, err)

	p := &test.Params{Tekton: cs.Pipeline, Kube: cs.Kube, Dynamic: dc}
	p.SetNamespace(defaultNS)
	return p
}

func TestArtifactList_ExplicitNamespace(t *testing.T) {
	tr := gitCloneTaskRun()
	tr.Namespace = "bar"
	p := seedCrossNamespaceClients(t, "foo", cb.UnstructuredTR(tr, version))

	out, err := test.ExecuteCommand(Command(p), "list", "--taskrun", tr.Name, "-n", "bar")
	assert.NilError(t, err)
	assert.Assert(t, strings.Contains(out, "source"), out)
}

func TestArtifactList_AllNamespaces(t *testing.T) {
	tr := gitCloneTaskRun()
	tr.Namespace = "bar"
	p := seedCrossNamespaceClients(t, "foo", cb.UnstructuredTR(tr, version))

	out, err := test.ExecuteCommand(Command(p), "list", "--taskrun", tr.Name, "--all-namespaces")
	assert.NilError(t, err)
	assert.Assert(t, strings.Contains(out, "source"), out)
}

func TestArtifactList_AllNamespaces_PipelineRun(t *testing.T) {
	pr := buildAndTestPipelineRun()
	pr.Namespace = "bar"
	trs := []*v1.TaskRun{gitCloneTaskRun(), buildImageTaskRun(), runTestsTaskRun()}
	objs := []runtime.Object{cb.UnstructuredPR(pr, version)}
	for _, tr := range trs {
		tr.Namespace = "bar"
		objs = append(objs, cb.UnstructuredTR(tr, version))
	}
	p := seedCrossNamespaceClients(t, "foo", objs...)

	out, err := test.ExecuteCommand(Command(p), "list", "--pipelinerun", pr.Name, "-A")
	assert.NilError(t, err)
	golden.Assert(t, out, "list-pipelinerun-table.golden")
}

func TestArtifactList_AllNamespaces_NotFound(t *testing.T) {
	p := seedCrossNamespaceClients(t, "foo")

	_, err := test.ExecuteCommand(Command(p), "list", "--taskrun", "missing", "-A")
	assert.ErrorContains(t, err, `no TaskRun named "missing" found in any namespace`)
}

func TestArtifactList_AllNamespaces_Ambiguous(t *testing.T) {
	first := gitCloneTaskRun()
	first.Name = "dup"
	first.Namespace = "ns1"
	second := gitCloneTaskRun()
	second.Name = "dup"
	second.Namespace = "ns2"
	p := seedCrossNamespaceClients(t, "foo", cb.UnstructuredTR(first, version), cb.UnstructuredTR(second, version))

	_, err := test.ExecuteCommand(Command(p), "list", "--taskrun", "dup", "-A")
	assert.ErrorContains(t, err, `found 2 TaskRuns named "dup"`)
}

func TestArtifactList_DefaultsToAllPipelineRuns_AllNamespaces(t *testing.T) {
	pr := buildAndTestPipelineRun()
	pr.Namespace = "bar"
	trs := []*v1.TaskRun{gitCloneTaskRun(), buildImageTaskRun(), runTestsTaskRun()}
	objs := []runtime.Object{cb.UnstructuredPR(pr, version)}
	for _, tr := range trs {
		tr.Namespace = "bar"
		objs = append(objs, cb.UnstructuredTR(tr, version))
	}
	p := seedCrossNamespaceClients(t, "foo", objs...)

	out, err := test.ExecuteCommand(Command(p), "list", "-A")
	assert.NilError(t, err)
	golden.Assert(t, out, "list-all-pipelineruns-all-namespaces-table.golden")
}
