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

package stepaction

import (
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	"github.com/tektoncd/cli/pkg/test"
	cb "github.com/tektoncd/cli/pkg/test/builder"
	testDynamic "github.com/tektoncd/cli/pkg/test/dynamic"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline/v1beta1"
	pipelinetest "github.com/tektoncd/pipeline/test"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/dynamic"
)

const versionv1beta1 = "v1beta1"

// created is a fixed creation time so that golden files stay stable
var created = time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)

func testStepActions() []*v1beta1.StepAction {
	return []*v1beta1.StepAction{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "kaniko",
				Namespace:         "foo",
				CreationTimestamp: metav1.Time{Time: created},
			},
			Spec: v1beta1.StepActionSpec{
				Description: "Builds an image",
				Image:       "gcr.io/kaniko-project/executor",
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "git-clone",
				Namespace:         "foo",
				Labels:            map[string]string{"app": "git"},
				CreationTimestamp: metav1.Time{Time: created},
			},
			Spec: v1beta1.StepActionSpec{
				Description: "Clones a repo",
				Image:       "alpine/git",
				Command:     []string{"git"},
				Args:        []string{"clone"},
				Params: v1.ParamSpecs{
					{Name: "url", Type: v1.ParamTypeString, Description: "repo url"},
					{Name: "revision", Type: v1.ParamTypeString, Description: "git revision", Default: v1.NewStructuredValues("main")},
				},
				Results: []v1.StepResult{
					{Name: "commit", Description: "the cloned commit"},
				},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name:              "lint",
				Namespace:         "bar",
				CreationTimestamp: metav1.Time{Time: created},
			},
			Spec: v1beta1.StepActionSpec{
				Description: "Runs a linter",
				Image:       "golangci/golangci-lint",
			},
		},
	}
}

func newDynamicClient(t *testing.T, sas []*v1beta1.StepAction) dynamic.Interface {
	t.Helper()
	tdc := testDynamic.Options{}
	objs := make([]runtime.Object, 0, len(sas))
	for _, sa := range sas {
		objs = append(objs, cb.UnstructuredV1beta1StepAction(sa, versionv1beta1))
	}
	dc, err := tdc.Client(objs...)
	if err != nil {
		t.Fatalf("unable to create dynamic client: %v", err)
	}
	return dc
}

func newParams(t *testing.T, dc dynamic.Interface) *test.Params {
	t.Helper()
	clock := clockwork.NewFakeClockAt(created)
	clock.Advance(time.Hour)
	ns := []*corev1.Namespace{
		{ObjectMeta: metav1.ObjectMeta{Name: "foo"}},
		{ObjectMeta: metav1.ObjectMeta{Name: "bar"}},
	}
	cs, _ := test.SeedTestData(t, pipelinetest.Data{Namespaces: ns})
	cs.Pipeline.Resources = cb.APIResourceList(versionv1beta1, []string{"stepaction"})
	return &test.Params{Tekton: cs.Pipeline, Clock: clock, Kube: cs.Kube, Dynamic: dc}
}

func TestStepAction_invalid(t *testing.T) {
	sa := Command(&test.Params{})
	out, err := test.ExecuteCommand(sa, "foobar")
	if err == nil {
		t.Errorf("No errors was defined. Output: %s", out)
	}
}
