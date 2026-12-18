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

package pipelinerun

import (
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tektoncd/cli/pkg/cli"
	"github.com/tektoncd/cli/pkg/exitcode"
	"github.com/tektoncd/cli/pkg/formatted"
	"github.com/tektoncd/cli/pkg/log"
	"github.com/tektoncd/cli/pkg/options"
	pipelinerunpkg "github.com/tektoncd/cli/pkg/pipelinerun"
	tektonv1 "github.com/tektoncd/pipeline/pkg/apis/pipeline/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	defaultLimit = 5
)

func logCommand(p cli.Params) *cobra.Command {
	opts := &options.LogOptions{Params: p}
	eg := `
Show the logs of PipelineRun named 'foo' from the namespace 'bar':

    tkn pipelinerun logs foo -n bar

Show the live logs of PipelineRun named 'foo' from namespace 'bar':

    tkn pipelinerun logs -f foo -n bar

Show the logs of PipelineRun named 'microservice-1' for task 'build' only from namespace 'bar':

    tkn pr logs microservice-1 -t build -n bar

Show the logs of PipelineRun named 'microservice-1' for all Tasks and steps (including init steps) from namespace 'foo':

    tkn pr logs microservice-1 -a -n foo

Show the logs of PipelineRun named 'microservice-1' for failed Tasks and steps only from namespace 'bar':

    tkn pr logs microservice-1 --log-failed -n bar

Show the logs of PipelineRun named 'foo' in JSON format:

    tkn pr logs foo -o json
`
	c := &cobra.Command{
		Use:                   "logs",
		DisableFlagsInUseLine: true,
		Short:                 "Show the logs of a PipelineRun",
		Annotations: map[string]string{
			"commandType": "main",
		},
		Example:           eg,
		ValidArgsFunction: formatted.ParentCompletion,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(args) != 0 {
				opts.PipelineRunName = args[0]
			}

			if !opts.Fzf {
				if _, ok := os.LookupEnv("TKN_USE_FZF"); ok {
					opts.Fzf = true
				}
			}

			opts.Stream = &cli.Stream{
				Out: cmd.OutOrStdout(),
				// In JSON mode Execute suppresses Cobra's advisory output by
				// setting the leaf command's error writer to io.Discard. Runtime
				// diagnostics must still use the root command's real stderr.
				Err: cmd.Root().ErrOrStderr(),
			}

			return Run(opts)
		},
	}

	c.Flags().BoolVarP(&opts.AllSteps, "all", "a", false, "show all logs including init steps injected by tekton")
	c.Flags().BoolVarP(&opts.Last, "last", "L", false, "show logs for last PipelineRun")
	c.Flags().BoolVarP(&opts.Fzf, "fzf", "F", false, "use fzf to select a PipelineRun")
	c.Flags().BoolVarP(&opts.Follow, "follow", "f", false, "stream live logs")
	c.Flags().BoolVarP(&opts.Timestamps, "timestamps", "", false, "show logs with timestamp")
	c.Flags().BoolVarP(&opts.Prefixing, "prefix", "", true, "prefix each log line with the log source (task name and step name)")
	c.Flags().StringVarP(&opts.Output, "output", "o", "", "Output format. One of: json")
	c.Flags().BoolVarP(&opts.Long, "long", "", false, "show logs with task display name (display name and step name)")
	c.Flags().BoolVarP(&opts.ExitWithPrError, "exit-with-pipelinerun-error", "E", false, "exit with pipelinerun to the unix shell, 0 if success, 1 if error or unknown status")
	c.Flags().BoolVarP(&opts.Failed, "log-failed", "", false, "show logs for failed tasks and steps only")
	c.Flags().StringSliceVarP(&opts.Tasks, "task", "t", []string{}, "show logs for mentioned Tasks only")
	c.Flags().IntVarP(&opts.Limit, "limit", "", defaultLimit, "lists number of PipelineRuns")
	return c
}

func Run(opts *options.LogOptions) error {
	if err := opts.ValidateOutputFormat(); err != nil {
		return err
	}

	if opts.Output == formatted.OutputJSON && opts.PipelineRunName == "" && !opts.Last {
		return exitcode.New(
			exitcode.InvalidInput,
			"JSON output requires a PipelineRun name or --last",
		)
	}

	if opts.PipelineRunName == "" {
		if err := opts.ValidateOpts(); err != nil {
			return err
		}
		if err := askRunName(opts); err != nil {
			return err
		}
	}

	lr, err := log.NewReader(log.LogTypePipeline, opts)
	if err != nil {
		return err
	}

	logC, errC, err := lr.Read()
	if err != nil {
		return err
	}
	defer lr.Cancel()

	if err := log.NewWriter(log.LogTypePipeline, opts.Prefixing).
		WithOutput(opts.Output).
		WithDisplayName(opts.Long).
		Write(opts.Stream, logC, errC); err != nil {
		return err
	}

	// Get PipelineRun status.
	if opts.ExitWithPrError {
		clients, err := opts.Params.Clients()
		if err != nil {
			return err
		}

		pr, err := pipelinerunpkg.GetPipelineRun(
			pipelineRunGroupResource,
			clients,
			opts.PipelineRunName,
			opts.Params.Namespace(),
		)
		if err != nil {
			return err
		}

		lr.Cancel()
		// The command must exit with the PipelineRun status; Cancel is called explicitly above.
		//nolint:gocritic // os.Exit intentionally bypasses deferred cleanup.
		os.Exit(prStatusToUnixStatus(pr))
	}

	return nil
}

func prStatusToUnixStatus(pr *tektonv1.PipelineRun) int {
	if len(pr.Status.Conditions) == 0 {
		// PipelineRun has no conditions yet; treat as a general failure
		// so the caller can distinguish from a successful run (0) without
		// conflicting with the "resource not found" exit code (2).
		return 1
	}
	if pr.Status.Conditions[0].Status == corev1.ConditionFalse {
		return 1
	}
	return 0
}

func askRunName(opts *options.LogOptions) error {
	lOpts := metav1.ListOptions{}

	// We are able to show much more than the default 5 with fzf, so let
	// increase that limit limited to 100
	if opts.Fzf && opts.Limit == defaultLimit {
		opts.Limit = 100
	}

	clients, err := opts.Params.Clients()
	if err != nil {
		return err
	}

	prs, err := pipelinerunpkg.GetAllPipelineRuns(pipelineRunGroupResource, lOpts, clients, opts.Params.Namespace(), opts.Limit, opts.Params.Time())
	if err != nil {
		return err
	}

	if len(prs) == 0 {
		output := opts.Stream.Out
		if opts.Output == formatted.OutputJSON {
			return &exitcode.Error{
				Code:    exitcode.NotFound,
				Message: "No PipelineRuns found",
			}
		}
		fmt.Fprint(output, "No PipelineRuns found")
		return nil
	}

	if len(prs) == 1 || opts.Last {
		opts.PipelineRunName = strings.Fields(prs[0])[0]
		return nil
	}

	if opts.Fzf {
		return opts.FuzzyAsk(options.ResourceNamePipelineRun, prs)
	}
	return opts.Ask(options.ResourceNamePipelineRun, prs)
}
