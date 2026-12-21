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

package formatted

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/spf13/cobra"
	"github.com/tektoncd/cli/pkg/exitcode"
	cliopts "k8s.io/cli-runtime/pkg/genericclioptions"
	"sigs.k8s.io/yaml"
)

const (
	// OutputJSON is the JSON output format.
	OutputJSON = "json"
	// OutputYAML is the YAML output format.
	OutputYAML = "yaml"
	// OutputNDJSON is the NDJSON (JSON Lines) output format.
	OutputNDJSON = "ndjson"
	// OutputFlagUsage is the shared --output flag help text for json/yaml commands.
	OutputFlagUsage = "Output format. One of: json|yaml"
	// DeleteOutputFlagUsage is --output help for delete commands that skip confirmation.
	DeleteOutputFlagUsage = "Output format. One of: json|yaml. Skips the confirmation prompt"
	// ListOutputFlagUsage is the shared --output flag help text for list commands
	// that support ndjson and field selection in addition to the standard formats.
	ListOutputFlagUsage = "Output format. One of: (json, yaml, ndjson, name, go-template, go-template-file, template, templatefile, jsonpath, jsonpath-as-json, jsonpath-file)."
	// ListShowManagedFieldsUsage is the shared --show-managed-fields help text for list commands.
	ListShowManagedFieldsUsage = "If true, keep the managedFields when printing objects in JSON, YAML, or NDJSON format."
	// FieldsFlagUsage is the shared --fields flag help text for list commands.
	FieldsFlagUsage = "Comma-separated list of fields to include in output (e.g. metadata.name,status.startTime); only used with --output json or --output ndjson. " +
		"Dots are treated as path separators, so label/annotation keys that contain dots (e.g. app.kubernetes.io/name) cannot be selected."
	// CancelledStatus is the user-facing requestedStatus for a cancel operation.
	CancelledStatus = "Cancelled"
)

// CancelItem is one cancelled resource in machine-readable cancel output.
type CancelItem struct {
	Kind            string `json:"kind"`
	Name            string `json:"name"`
	Namespace       string `json:"namespace"`
	RequestedStatus string `json:"requestedStatus"`
}

// CancelResult is the machine-readable result of a cancel operation.
type CancelResult struct {
	Cancelled []CancelItem `json:"cancelled"`
}

// DeleteResult is the machine-readable result of a delete operation.
type DeleteResult struct {
	Deleted []string `json:"deleted"`
}

// NewDeleteResult builds a DeleteResult from a list of successfully deleted names.
func NewDeleteResult(names []string) DeleteResult {
	if names == nil {
		names = []string{}
	}
	return DeleteResult{Deleted: names}
}

// NewCancelResult builds a CancelResult for a single cancelled resource.
func NewCancelResult(kind, name, namespace, requestedStatus string) CancelResult {
	if requestedStatus == "" {
		requestedStatus = CancelledStatus
	}
	return CancelResult{
		Cancelled: []CancelItem{{
			Kind:            kind,
			Name:            name,
			Namespace:       namespace,
			RequestedStatus: requestedStatus,
		}},
	}
}

// NormalizeOutput lowercases and trims an --output value.
func NormalizeOutput(format string) string {
	return strings.ToLower(strings.TrimSpace(format))
}

// IsStructured reports whether format is json or yaml.
func IsStructured(format string) bool {
	switch NormalizeOutput(format) {
	case OutputJSON, OutputYAML:
		return true
	default:
		return false
	}
}

// PrintStructuredOutput writes obj to w as pretty-printed JSON or YAML.
func PrintStructuredOutput(w io.Writer, format string, obj interface{}) error {
	switch NormalizeOutput(format) {
	case OutputJSON:
		data, err := json.MarshalIndent(obj, "", "    ")
		if err != nil {
			return err
		}
		data = append(data, '\n')
		_, err = w.Write(data)
		return err
	case OutputYAML:
		data, err := yaml.Marshal(obj)
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	default:
		return exitcode.New(exitcode.InvalidInput, "invalid structured output format %q: must be json or yaml", format)
	}
}

// ResolveListOutput reads the --output flag from cmd, validates fields (the
// --fields flag values of a list command), and enforces that --fields is
// only used together with --output json or --output ndjson. It returns the
// normalized (lowercased, trimmed) --output value for the caller to switch
// on, so callers don't need to special-case "-o NDJSON" or "-o JSON" - this
// matches how the underlying json/yaml/name printers already treat --output
// case-insensitively.
func ResolveListOutput(cmd *cobra.Command, fields []string) (string, error) {
	output, err := cmd.LocalFlags().GetString("output")
	if err != nil {
		return "", fmt.Errorf("output option not set properly: %w", err)
	}
	output = NormalizeOutput(output)

	if err := ValidateFields(fields); err != nil {
		return "", exitcode.New(exitcode.InvalidInput, "%v", err)
	}

	if len(fields) > 0 && output != OutputNDJSON && output != OutputJSON {
		return "", exitcode.New(exitcode.InvalidInput, "--fields is only supported with --output json or --output ndjson")
	}

	return output, nil
}

// WrapPrinterError adjusts the error from (*cliopts.PrintFlags).ToPrinter so
// its "allowed formats are: ..." list includes ndjson. ndjson is handled
// entirely by list commands before ToPrinter is ever called, so the vendored
// k8s.io/cli-runtime printer flags have no idea it exists and omit it from
// NoCompatiblePrinterError. Any other error is returned unchanged.
func WrapPrinterError(err error) error {
	var npErr cliopts.NoCompatiblePrinterError
	if !errors.As(err, &npErr) {
		return err
	}

	output := ""
	if npErr.OutputFormat != nil {
		output = *npErr.OutputFormat
	}
	formats := append([]string{OutputNDJSON}, npErr.AllowedFormats...)
	sort.Strings(formats)

	return exitcode.New(exitcode.InvalidInput, "unable to match a printer suitable for the output format %q, allowed formats are: %s", output, strings.Join(formats, ","))
}

// SetListFlagUsage sets the shared --output and --show-managed-fields usage
// strings used by list commands that support ndjson and field selection.
// It must be called after f.AddFlags(c) has registered those flags.
func SetListFlagUsage(c *cobra.Command) {
	c.Flags().Lookup("output").Usage = ListOutputFlagUsage
	c.Flags().Lookup("show-managed-fields").Usage = ListShowManagedFieldsUsage
}
