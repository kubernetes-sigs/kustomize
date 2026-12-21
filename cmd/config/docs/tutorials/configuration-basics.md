## Configuration Basics

### Synopsis

`kustomize cfg` provides tools for inspecting and searching local Kubernetes
configuration. You can run these examples without a Kubernetes cluster.

Create a directory named `demo` and save the following as `demo/deployment.yaml`:

    apiVersion: apps/v1
    kind: Deployment
    metadata:
      name: nginx
    spec:
      replicas: 2
      selector:
        matchLabels:
          app: nginx
      template:
        metadata:
          labels:
            app: nginx
        spec:
          containers:
          - name: nginx
            image: nginx:1.28

Run the following commands from the directory containing `demo`.

### View resources with `tree`

List the resources by file:

    kustomize cfg tree demo/

Show common fields with flags such as `--replicas` and `--image`, or specify a
field path with `--field`:

    kustomize cfg tree demo/ --replicas --image --field metadata.name

### Print resources with `cat`

Print the complete YAML for the resources in the directory. Use `--annotate`
to include the source file of each resource.

    kustomize cfg cat demo/ --annotate

### Search resources with `grep`

Match a resource by name:

    kustomize cfg grep "metadata.name=nginx" demo/

Select a list element by matching one of its fields. Escape a literal dot in
a search value with `\.`:

    kustomize cfg grep "spec.template.spec.containers[name=nginx].image=nginx:1\.28" demo/

Pipe the matches to `tree` to see which deployments have more than one replica:

    kustomize cfg grep "spec.replicas>1" demo/ | kustomize cfg tree - --replicas

Use `--invert-match` to print resources that do not match a query. The
following command prints no resources because the deployment has two replicas:

    kustomize cfg grep "spec.replicas=2" demo/ --invert-match

### Inspect resources in a cluster

If you have a cluster and `kubectl` access, you can pipe live resources to
`tree`. The `owners` graph groups resources by their owner references.

    kubectl get deployments,replicasets,pods -o yaml | kustomize cfg tree - --graph-structure owners --replicas

### Troubleshoot invalid YAML

When Kustomize cannot parse a manifest, check the file and line reported in the
error. Pass `--stack-trace` if you need the call stack while debugging.
