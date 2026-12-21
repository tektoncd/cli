## tkn pipelinerun list

Lists PipelineRuns in a namespace

***Aliases**: ls*

### Usage

```
tkn pipelinerun list
```

### Synopsis

Lists PipelineRuns in a namespace

### Examples

List all PipelineRuns of Pipeline 'foo':

    tkn pipelinerun list foo -n bar

List all PipelineRuns in a namespace 'foo':

    tkn pr list -n foo

List PipelineRuns as a JSON array:

    tkn pipelinerun list -o json

List PipelineRuns as a YAML array:

    tkn pipelinerun list -o yaml

List PipelineRuns with specific fields only:

    tkn pipelinerun list --fields metadata.name,status.conditions.0.reason -o json

List PipelineRuns as NDJSON (newline-delimited JSON, one object per line):

    tkn pipelinerun list -o ndjson

List specific fields as NDJSON:

    tkn pipelinerun list --fields metadata.name,status.startTime,status.completionTime -o ndjson


### Options

```
  -A, --all-namespaces                list PipelineRuns from all namespaces
      --allow-missing-template-keys   If true, ignore any errors in templates when a field or map key is missing in the template. Only applies to golang and jsonpath output formats. (default true)
      --fields strings                Comma-separated list of fields to include in output (e.g. metadata.name,status.startTime); only used with --output json or --output ndjson. Dots are treated as path separators, so label/annotation keys that contain dots (e.g. app.kubernetes.io/name) cannot be selected.
  -h, --help                          help for list
      --label string                  A selector (label query) to filter on, supports '=', '==', and '!='
      --limit int                     Limits the number of PipelineRuns. If the limit value is 0 returns all
      --no-headers                    do not print column headers with output (default print column headers with output)
  -o, --output string                 Output format. One of: (json, yaml, ndjson, name, go-template, go-template-file, template, templatefile, jsonpath, jsonpath-as-json, jsonpath-file).
      --reverse                       list PipelineRuns in reverse order
      --show-managed-fields           If true, keep the managedFields when printing objects in JSON, YAML, or NDJSON format.
      --template string               Template string or path to template file to use when -o=go-template, -o=go-template-file. The template format is golang templates [http://golang.org/pkg/text/template/#pkg-overview].
```

### Options inherited from parent commands

```
  -c, --context string      name of the kubeconfig context to use (default: kubectl config current-context)
  -k, --kubeconfig string   kubectl config file (default: $HOME/.kube/config)
  -n, --namespace string    namespace to use (default: from $KUBECONFIG)
  -C, --no-color            disable coloring (default: false)
```

### SEE ALSO

* [tkn pipelinerun](tkn_pipelinerun.md)	 - Manage PipelineRuns

