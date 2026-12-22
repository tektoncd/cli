## tkn artifact list

List and print a Tekton artifacts from Taskrun or Pipelinerun

### Usage

```
tkn artifact list
```

### Synopsis

List the artifacts recorded on a PipelineRun or TaskRun.

### Examples

List the artifacts of every PipelineRun in the current namespace:

    tkn artifact list

List all artifacts from a PipelineRun:

    tkn artifact list --pipelinerun build-and-test-pb4n4

List all artifacts from a TaskRun:

    tkn artifact list --taskrun build-and-test-pb4n4-build-image

Filter by type ('content' or 'reference'):

    tkn artifact list --pipelinerun build-and-test-pb4n4 --type content

List all artifacts associated with a PipelineRun or TaskRun in a specific namespace:

    tkn artifact list --pipelinerun build-and-test-pb4n4 -n my-namespace


### Options

```
  -A, --all-namespaces       search the PipelineRun or TaskRun across all namespaces
  -h, --help                 help for list
      --no-headers           do not print column headers with output (default print column headers with output)
  -o, --output string        Output format. One of: json|ndjson
  -p, --pipelinerun string   List artifacts produced by this PipelineRun
  -t, --taskrun string       List artifacts produced by this TaskRun
      --type string          Filter by artifact type. One of: content|reference
```

### Options inherited from parent commands

```
  -n, --namespace string   namespace to use (default: from $KUBECONFIG)
  -C, --no-color           disable coloring (default: false)
```

### SEE ALSO

* [tkn artifact](tkn_artifact.md)	 - Manage artifacts for tekton

