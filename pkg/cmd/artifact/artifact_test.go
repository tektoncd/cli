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
	"errors"
	"strings"
	"testing"

	"gotest.tools/v3/assert"
	"gotest.tools/v3/golden"

	"github.com/tektoncd/cli/pkg/cli"
	cmd "github.com/tektoncd/cli/pkg/cmd"
	"github.com/tektoncd/cli/pkg/test"
	"k8s.io/client-go/rest"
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

// failingParams wraps test.Params with a Clients() that always fails, so
// tests can exercise commands that must not require a cluster connection.
type failingParams struct {
	*test.Params
}

func (p *failingParams) Clients(_ ...*rest.Config) (*cli.Clients, error) {
	return nil, errors.New("kubernetes client initialization failed")
}

// TestArtifactCommandWithoutKubernetesClients is a regression test: the
// artifact group and its still-stubbed subcommands must not require client
// initialization — `tkn artifact` prints its help even on a machine without
// a kubeconfig (the "kubernetes": "false" annotation skips the pre-run's
// p.Clients() call, mirroring the bundle precedent). `list` is implemented
// against the cluster now, so it is covered separately below instead of in
// this loop.
func TestArtifactCommandWithoutKubernetesClients(t *testing.T) {
	p := &failingParams{Params: &test.Params{}}
	root := cmd.Root(p)

	out, err := test.ExecuteCommand(root, "artifact")
	assert.NilError(t, err)
	golden.Assert(t, out, "artifact-command.golden")

	for _, sub := range []string{"describe", "download", "tree"} {
		out, err := test.ExecuteCommand(root, "artifact", sub)
		assert.NilError(t, err)
		assert.Assert(t, strings.Contains(out, "Usage:"),
			"stub %q did not print help: %q", sub, out)
	}
}

// TestArtifactListRequiresKubernetesClients is the counterpart regression
// test for `list`: unlike the remaining stubs, it is implemented against
// the cluster, so it must surface a client-initialization failure instead
// of silently falling back to help output.
func TestArtifactListRequiresKubernetesClients(t *testing.T) {
	p := &failingParams{Params: &test.Params{}}
	root := cmd.Root(p)

	_, err := test.ExecuteCommand(root, "artifact", "list", "--taskrun", "foo")
	assert.ErrorContains(t, err, "kubernetes client initialization failed")
}
