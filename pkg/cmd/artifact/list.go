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
	"text/tabwriter"
	"text/template"

	"github.com/spf13/cobra"
	"github.com/tektoncd/cli/pkg/artifact"
	"github.com/tektoncd/cli/pkg/cli"
	"github.com/tektoncd/cli/pkg/exitcode"
	"github.com/tektoncd/cli/pkg/formatted"
)

const listTemplate = `{{- $items := .Items -}}{{- if eq (len $items) 0 -}}
No artifacts found
{{ else -}}
{{- if not $.NoHeaders -}}
{{- if $.ShowNamespace }}NAMESPACE	{{ end -}}
{{- if $.ShowPipelineRun }}PIPELINERUN	{{ end -}}
NAME	TYPE	TASK	SUBJECT	SIZE	MEDIA TYPE	LOCATION
{{ end -}}
{{- range $_, $item := $items -}}
{{- if $.ShowNamespace }}{{ $item.Namespace }}	{{ end -}}
{{- if $.ShowPipelineRun }}{{ $item.PipelineRun }}	{{ end -}}
{{ $item.Name }}	{{ $item.Type }}	{{ $item.Task }}	{{ formatSubject $item.Subject }}	{{ formatSize $item.SizeBytes }}	{{ formatMediaType $item.MediaType }}	{{ formatDash $item.Location }}
{{ end -}}
{{- end -}}
`

// ListOptions holds the flags for `tkn artifact list`.
type ListOptions struct {
	PipelineRunName string
	TaskRunName     string
	Type            string
	NoHeaders       bool
	Output          string
	AllNamespaces   bool
}

// listCommand lists the artifacts recorded on a PipelineRun or TaskRun.
func listCommand(p cli.Params) *cobra.Command {
	opts := &ListOptions{}

	eg := `List the artifacts of every PipelineRun in the current namespace:

    tkn artifact list

List all artifacts from a PipelineRun:

    tkn artifact list --pipelinerun build-and-test-pb4n4

List all artifacts from a TaskRun:

    tkn artifact list --taskrun build-and-test-pb4n4-build-image

Filter by type ('content' or 'reference'):

    tkn artifact list --pipelinerun build-and-test-pb4n4 --type content

List all artifacts associated with a PipelineRun or TaskRun in a specific namespace:

    tkn artifact list --pipelinerun build-and-test-pb4n4 -n my-namespace
`

	c := &cobra.Command{
		Use:     "list",
		Short:   "List and print a Tekton artifacts from Taskrun or Pipelinerun",
		Long:    "List the artifacts recorded on a PipelineRun or TaskRun.",
		Example: eg,
		Annotations: map[string]string{
			"commandType":  "main",
			"experimental": "",
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return run(p, cmd, opts)
		},
	}

	c.Flags().StringVarP(&opts.PipelineRunName, "pipelinerun", "p", "", "List artifacts produced by this PipelineRun")
	c.Flags().StringVarP(&opts.TaskRunName, "taskrun", "t", "", "List artifacts produced by this TaskRun")
	c.Flags().StringVar(&opts.Type, "type", "", "Filter by artifact type. One of: content|reference")
	c.Flags().BoolVarP(&opts.NoHeaders, "no-headers", "", false, "do not print column headers with output (default print column headers with output)")
	c.Flags().StringVarP(&opts.Output, "output", "o", "", "Output format. One of: json|ndjson")
	c.Flags().BoolVarP(&opts.AllNamespaces, "all-namespaces", "A", false, "search the PipelineRun or TaskRun across all namespaces")

	return c
}

func run(p cli.Params, cmd *cobra.Command, opts *ListOptions) error {
	if opts.PipelineRunName != "" && opts.TaskRunName != "" {
		return exitcode.New(exitcode.InvalidInput, "cannot specify both --pipelinerun and --taskrun")
	}
	if opts.Type != "" && opts.Type != artifact.TypeContent && opts.Type != artifact.TypeReference {
		return exitcode.New(exitcode.InvalidInput, "invalid --type %q: must be %q or %q", opts.Type, artifact.TypeContent, artifact.TypeReference)
	}

	cs, err := p.Clients()
	if err != nil {
		return err
	}

	ns := p.Namespace()
	if opts.AllNamespaces {
		ns = ""
	}

	listAll := opts.PipelineRunName == "" && opts.TaskRunName == ""

	var items []artifact.Item
	switch {
	case opts.PipelineRunName != "":
		items, err = artifact.ListForPipelineRun(cs, opts.PipelineRunName, ns)
	case opts.TaskRunName != "":
		items, err = artifact.ListForTaskRun(cs, opts.TaskRunName, ns)
	default:
		items, err = artifact.ListForAllPipelineRuns(cs, ns)
	}
	if err != nil {
		return err
	}
	items = artifact.FilterByType(items, opts.Type)

	switch formatted.NormalizeOutput(opts.Output) {
	case "":
		return printTable(cmd, items, opts.NoHeaders, listAll, listAll && opts.AllNamespaces)
	case formatted.OutputNDJSON:
		return formatted.PrintNDJSON(cmd.OutOrStdout(), items)
	case formatted.OutputJSON:
		return formatted.PrintStructuredOutput(cmd.OutOrStdout(), formatted.OutputJSON, items)
	default:
		return exitcode.New(exitcode.InvalidInput, "invalid --output %q: must be json or ndjson", opts.Output)
	}
}

func printTable(cmd *cobra.Command, items []artifact.Item, noHeaders, showPipelineRun, showNamespace bool) error {
	funcMap := template.FuncMap{
		"formatSubject":   formatSubject,
		"formatSize":      formatted.ByteSize,
		"formatMediaType": formatDash,
		"formatDash":      formatDash,
	}

	w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 5, 3, ' ', tabwriter.TabIndent)
	t := template.Must(template.New("List Artifacts").Funcs(funcMap).Parse(listTemplate))

	data := struct {
		Items           []artifact.Item
		NoHeaders       bool
		ShowPipelineRun bool
		ShowNamespace   bool
	}{Items: items, NoHeaders: noHeaders, ShowPipelineRun: showPipelineRun, ShowNamespace: showNamespace}

	if err := t.Execute(w, data); err != nil {
		return err
	}
	return w.Flush()
}

func formatSubject(subject bool) string {
	if subject {
		return "✓"
	}
	return "-"
}

func formatDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
