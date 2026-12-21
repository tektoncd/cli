## tkn artifact

Manage artifacts for tekton

***Aliases**: tka,artifacts*

### Usage

```
tkn artifact
```

### Synopsis

Manage Tekton Artifacts

### Options

```
  -h, --help               help for artifact
  -n, --namespace string   namespace to use (default: from $KUBECONFIG)
  -C, --no-color           disable coloring (default: false)
```

### SEE ALSO

* [tkn](tkn.md)	 - CLI for tekton pipelines
* [tkn artifact describe](tkn_artifact_describe.md)	 - Show details of specific artifact
* [tkn artifact download](tkn_artifact_download.md)	 - Download artifact content to local path (If OCI use oci compatible tools, if inline just decode)
* [tkn artifact list](tkn_artifact_list.md)	 - List and print a Tekton artifacts from Taskrun or Pipelinerun
* [tkn artifact tree](tkn_artifact_tree.md)	 - Show artifact dependency tree across pipeline tasks

