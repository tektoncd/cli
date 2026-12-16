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
	"fmt"

	"github.com/spf13/cobra"
	"github.com/tektoncd/cli/pkg/actions"
	"github.com/tektoncd/cli/pkg/cli"
	"github.com/tektoncd/cli/pkg/deleter"
	"github.com/tektoncd/cli/pkg/exitcode"
	"github.com/tektoncd/cli/pkg/formatted"
	"github.com/tektoncd/cli/pkg/options"
	"github.com/tektoncd/pipeline/pkg/apis/pipeline/v1beta1"
	"go.uber.org/multierr"
	"k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// stepActionExists validates that the arguments are valid StepAction names
func stepActionExists(args []string, p cli.Params) ([]string, error) {
	availableNames := make([]string, 0)
	c, err := p.Clients()
	if err != nil {
		return availableNames, err
	}
	var errorList error
	ns := p.Namespace()
	for _, name := range args {
		var sa *v1beta1.StepAction
		if err := actions.GetV1(stepactionGroupResource, c, name, ns, metav1.GetOptions{}, &sa); err != nil {
			if errors.IsNotFound(err) {
				err = &exitcode.Error{Code: exitcode.NotFound, Message: fmt.Sprintf("StepAction %s not found in namespace %s", name, ns), Err: err}
			}
			errorList = multierr.Append(errorList, err)
			continue
		}
		availableNames = append(availableNames, name)
	}
	return availableNames, errorList
}

func deleteCommand(p cli.Params) *cobra.Command {
	opts := &options.DeleteOptions{Resource: "StepAction", ForceDelete: false, DeleteAllNs: false}
	eg := `Delete StepActions with names 'foo' and 'bar' in namespace 'quux':

    tkn stepaction delete foo bar -n quux

or

    tkn stepaction rm foo bar -n quux

Delete a StepAction and print the result as JSON:

    tkn stepaction delete foo -n quux -o json

Delete a StepAction and print the result as YAML:

    tkn stepaction delete foo -n quux -o yaml

Delete all StepActions in a namespace and print the result as JSON:

    tkn stepaction delete --all -n quux -o json

Delete all StepActions in a namespace and print the result as YAML:

    tkn stepaction delete --all -n quux -o yaml

Using -o json or -o yaml skips the confirmation prompt.
`

	output := ""

	c := &cobra.Command{
		Use:               "delete",
		Aliases:           []string{"rm"},
		Short:             "Delete StepActions in a namespace",
		Example:           eg,
		ValidArgsFunction: formatted.ParentCompletion,
		Args:              cobra.MinimumNArgs(0),
		SilenceUsage:      true,
		Annotations: map[string]string{
			"commandType": "main",
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			s := &cli.Stream{
				In:  cmd.InOrStdin(),
				Out: cmd.OutOrStdout(),
				Err: cmd.OutOrStderr(),
			}

			if output != "" {
				output = formatted.NormalizeOutput(output)
				if !formatted.IsStructured(output) {
					return exitcode.New(exitcode.InvalidInput, "invalid output format %q: must be json or yaml", output)
				}
				opts.ForceDelete = true
			}

			availableNames, errs := stepActionExists(args, p)
			if len(availableNames) == 0 && errs != nil {
				return errs
			}

			if err := opts.CheckOptions(s, availableNames, p.Namespace()); err != nil {
				return err
			}

			if err := deleteStepActions(s, p, availableNames, opts.DeleteAllNs, output); err != nil {
				return err
			}
			return errs
		},
	}
	c.Flags().StringVarP(&output, "output", "o", "", formatted.DeleteOutputFlagUsage)
	c.Flags().BoolVarP(&opts.ForceDelete, "force", "f", false, "Whether to force deletion (default: false)")
	c.Flags().BoolVarP(&opts.DeleteAllNs, "all", "", false, "Delete all StepActions in a namespace (default: false)")

	return c
}

func deleteStepActions(s *cli.Stream, p cli.Params, saNames []string, deleteAll bool, output string) error {
	cs, err := p.Clients()
	if err != nil {
		return fmt.Errorf("failed to create tekton client")
	}
	d := deleter.New("StepAction", func(name string) error {
		return actions.Delete(stepactionGroupResource, cs.Dynamic, cs.Tekton.Discovery(), name, p.Namespace(), metav1.DeleteOptions{})
	})

	if deleteAll {
		saNames, err = getAllStepActionNames(cs, p.Namespace())
		if err != nil {
			return err
		}
	}
	d.Delete(saNames)

	if formatted.IsStructured(output) {
		if err := formatted.PrintStructuredOutput(s.Out, output, formatted.NewDeleteResult(d.SuccessfulDeletes())); err != nil {
			return err
		}
		return d.Errors()
	}
	if !deleteAll {
		d.PrintSuccesses(s)
	} else if d.Errors() == nil {
		fmt.Fprintf(s.Out, "All StepActions deleted in namespace %q\n", p.Namespace())
	}
	return d.Errors()
}
