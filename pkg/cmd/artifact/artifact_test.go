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

package artifact_test

import (
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/golden"

	cmd "github.com/tektoncd/cli/pkg/cmd"
	"github.com/tektoncd/cli/pkg/test"
)

// TestArtifactCommand verifies the bare `tkn artifact` view: the
// experimental warning, the command help, aliases, the registered
// subcommands with their one-line descriptions, and the flags.
func TestArtifactCommand(t *testing.T) {
	p := &test.Params{}
	root := cmd.Root(p)

	out, err := test.ExecuteCommand(root, "artifact")
	assert.NilError(t, err)
	golden.Assert(t, out, "artifact-command.golden")
}

// TestArtifactCommandInRootHelp verifies the root help lists the artifact
// command with its one-line description. An explicit "--help" arg keeps
// cobra from falling back to os.Args[1:] (the go test binary's own flags).
func TestArtifactCommandInRootHelp(t *testing.T) {
	p := &test.Params{}
	root := cmd.Root(p)

	out, err := test.ExecuteCommand(root, "--help")
	assert.NilError(t, err)
	golden.Assert(t, out, "root-help.golden")
}
