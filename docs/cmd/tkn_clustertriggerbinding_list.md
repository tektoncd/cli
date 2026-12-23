## tkn clustertriggerbinding list

Lists ClusterTriggerBindings in a namespace

***Aliases**: ls*

### Usage

```
tkn clustertriggerbinding list
```

### Synopsis

Lists ClusterTriggerBindings in a namespace

### Examples

List all ClusterTriggerBindings:

	tkn clustertriggerbinding list

or

	tkn ctb ls

List ClusterTriggerBindings as a JSON array:

	tkn clustertriggerbinding list -o json

List ClusterTriggerBindings as a YAML array:

	tkn clustertriggerbinding list -o yaml


### Options

```
      --allow-missing-template-keys   If true, ignore any errors in templates when a field or map key is missing in the template. Only applies to golang and jsonpath output formats. (default true)
      --fields strings                Comma-separated list of fields to include in output (e.g. metadata.name,status.startTime); only used with --output json or --output ndjson. Dots are treated as path separators, so label/annotation keys that contain dots (e.g. app.kubernetes.io/name) cannot be selected.
  -h, --help                          help for list
      --no-headers                    do not print column headers with output (default print column headers with output)
  -o, --output string                 Output format. One of: (json, yaml, ndjson, name, go-template, go-template-file, template, templatefile, jsonpath, jsonpath-as-json, jsonpath-file).
      --show-managed-fields           If true, keep the managedFields when printing objects in JSON, YAML, or NDJSON format.
      --template string               Template string or path to template file to use when -o=go-template, -o=go-template-file. The template format is golang templates [http://golang.org/pkg/text/template/#pkg-overview].
```

### Options inherited from parent commands

```
  -c, --context string      name of the kubeconfig context to use (default: kubectl config current-context)
  -k, --kubeconfig string   kubectl config file (default: $HOME/.kube/config)
  -C, --no-color            disable coloring (default: false)
```

### SEE ALSO

* [tkn clustertriggerbinding](tkn_clustertriggerbinding.md)	 - Manage ClusterTriggerBindings

