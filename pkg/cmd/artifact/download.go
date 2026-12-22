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
)

// downloadCommand downloads artifact content to a local path.
// Stub: registers the command with its one-line description so the parent
// help view matches the design; the implementation lands with its own story.
func downloadCommand(_ cli.Params) *cobra.Command {
	return &cobra.Command{
		Use:   "download",
		Short: "Download artifact content to local path (If OCI use oci compatible tools, if inline just decode)",
		// Stub behavior: print this command's help until the implementation
		// lands with its own story. Being runnable also keeps the command an
		// "Available Command" in the parent's help view.
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
		Annotations: map[string]string{
			"commandType": "main",
			"kubernetes":  "false",
		},
	}
}
