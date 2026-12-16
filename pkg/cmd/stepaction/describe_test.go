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
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/AlecAivazis/survey/v2/terminal"
	goexpect "github.com/Netflix/go-expect"
	"github.com/tektoncd/cli/pkg/options"
	"github.com/tektoncd/cli/pkg/test"
	"github.com/tektoncd/cli/test/prompt"
	v1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline/v1beta1"
	"gotest.tools/v3/golden"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func scriptStepAction() *v1beta1.StepAction {
	return &v1beta1.StepAction{
		ObjectMeta: metav1.ObjectMeta{
			Name:              "print",
			Namespace:         "foo",
			Annotations:       map[string]string{"tekton.dev/displayName": "Print"},
			CreationTimestamp: metav1.Time{Time: created},
		},
		Spec: v1beta1.StepActionSpec{
			Description: "Prints its params",
			Image:       "alpine",
			Script:      "#!/bin/sh\necho \"$(params.words[*])\"\n",
			WorkingDir:  "/workspace",
			Params: v1.ParamSpecs{
				{
					Name:        "words",
					Type:        v1.ParamTypeArray,
					Description: "words to print",
					Default:     v1.NewStructuredValues("hello", "world"),
				},
				{
					Name:        "image",
					Type:        v1.ParamTypeObject,
					Description: "image reference",
					Properties: map[string]v1.PropertySpec{
						"url":    {Type: v1.ParamTypeString},
						"digest": {Type: v1.ParamTypeString},
					},
					Default: v1.NewObject(map[string]string{"url": "alpine", "digest": "sha256:abc"}),
				},
			},
			Results: []v1.StepResult{
				{Name: "list", Type: v1.ResultsTypeArray, Description: "printed words"},
			},
		},
	}
}

func TestStepActionDescribe(t *testing.T) {
	tests := []struct {
		name        string
		stepActions []*v1beta1.StepAction
		args        []string
		wantError   bool
	}{
		{
			name:        "With params and results",
			stepActions: testStepActions(),
			args:        []string{"describe", "git-clone", "-n", "foo"},
		},
		{
			name:        "With script and structured defaults",
			stepActions: []*v1beta1.StepAction{scriptStepAction()},
			args:        []string{"describe", "print", "-n", "foo"},
		},
		{
			name:        "Auto select single StepAction",
			stepActions: []*v1beta1.StepAction{scriptStepAction()},
			args:        []string{"describe", "-n", "foo"},
		},
		{
			name:        "Output json",
			stepActions: testStepActions(),
			args:        []string{"describe", "kaniko", "-n", "foo", "-o", "json"},
		},
		{
			name:        "Output yaml",
			stepActions: testStepActions(),
			args:        []string{"describe", "kaniko", "-n", "foo", "-o", "yaml"},
		},
		{
			name:        "Not found",
			stepActions: testStepActions(),
			args:        []string{"describe", "missing", "-n", "foo"},
			wantError:   true,
		},
		{
			name:        "No StepActions",
			stepActions: nil,
			args:        []string{"describe", "-n", "foo"},
			wantError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := newParams(t, newDynamicClient(t, tt.stepActions))
			out, err := test.ExecuteCommand(Command(p), tt.args...)
			if tt.wantError {
				if err == nil {
					t.Fatal("error expected here")
				}
				out = err.Error()
			} else if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			golden.Assert(t, out, strings.ReplaceAll(fmt.Sprintf("%s.golden", t.Name()), "/", "-"))
		})
	}
}

func TestStepActionDescribe_SelectJSON(t *testing.T) {
	dc := newDynamicClient(t, testStepActions())

	pt := prompt.Prompt{
		Procedure: func(c *goexpect.Console) error {
			if _, err := c.ExpectString("Select stepaction:"); err != nil {
				return err
			}
			if _, err := c.SendLine("kaniko"); err != nil {
				return err
			}
			_, err := c.ExpectEOF()
			return err
		},
	}
	pt.RunTest(t, pt.Procedure, func(stdio terminal.Stdio) error {
		p := newParams(t, dc)
		p.SetNamespace("foo")
		c := describeCommandWithOptions(&options.DescribeOptions{Params: p, AskOpts: prompt.WithStdio(stdio)})
		stdout, stderr := new(bytes.Buffer), new(bytes.Buffer)
		c.SetOut(stdout)
		c.SetErr(stderr)
		c.SetArgs([]string{"-o", "json"})
		if err := c.Execute(); err != nil {
			return err
		}

		// Only the object may be on stdout, the prompt went to the terminal.
		golden.Assert(t, stdout.String(), fmt.Sprintf("%s.golden", t.Name()))
		return nil
	})
}
