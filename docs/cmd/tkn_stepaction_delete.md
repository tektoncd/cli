## tkn stepaction delete

Delete StepActions in a namespace

***Aliases**: rm*

### Usage

```
tkn stepaction delete
```

### Synopsis

Delete StepActions in a namespace

### Examples

Delete StepActions with names 'foo' and 'bar' in namespace 'quux':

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


### Options

```
      --all             Delete all StepActions in a namespace (default: false)
  -f, --force           Whether to force deletion (default: false)
  -h, --help            help for delete
  -o, --output string   Output format. One of: json|yaml. Skips the confirmation prompt
```

### Options inherited from parent commands

```
  -c, --context string      name of the kubeconfig context to use (default: kubectl config current-context)
  -k, --kubeconfig string   kubectl config file (default: $HOME/.kube/config)
  -n, --namespace string    namespace to use (default: from $KUBECONFIG)
  -C, --no-color            disable coloring (default: false)
```

### SEE ALSO

* [tkn stepaction](tkn_stepaction.md)	 - Manage StepActions

