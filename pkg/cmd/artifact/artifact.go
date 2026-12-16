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
	"github.com/spf13/cobra"
	"github.com/tektoncd/cli/pkg/cli"
	"github.com/tektoncd/cli/pkg/cli/prerun"
	"github.com/tektoncd/cli/pkg/flags"
)

// Command returns the root-level `artifact` command group (TEP-0192/0193).
// It is an experimental command, following the `bundle` precedent: bare
// invocation prints the group help (the root command tree's
// reconfigureCmdWithSubcmd wiring turns it into a runnable command whose
// zero-arg behavior is its help), and every execution prints the
// experimental warning first.
//
// The subcommands are registered as minimal stubs carrying their one-line
// descriptions; their implementation lands with their own stories.
func Command(p cli.Params) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "artifact",
		Aliases: []string{"tka", "artifacts"},
		Short:   "Manage Tekton Artifacts",
		Long:    "Manage artifacts for tekton",
		// "kubernetes": "false" skips the kubeconfig/client initialization
		// in the pre-run: the group and its subcommands are help-only
		// stubs, so `tkn artifact` must print help on machines without a
		// cluster (mirrors the bundle precedent). Each subcommand drops the
		// annotation in the PR that implements it against the cluster.
		Annotations: map[string]string{
			"commandType":  "main",
			"experimental": "",
			"kubernetes":   "false",
		},
		PersistentPreRunE: prerun.PersistentPreRunE(p),
	}

	flags.AddTektonOptions(cmd)
	_ = cmd.PersistentFlags().MarkHidden("context")
	_ = cmd.PersistentFlags().MarkHidden("kubeconfig")
	_ = cmd.PersistentFlags().MarkHidden("namespace")
	cmd.AddCommand(
		listCommand(p),
		describeCommand(p),
		downloadCommand(p),
		treeCommand(p),
	)
	return cmd
}
