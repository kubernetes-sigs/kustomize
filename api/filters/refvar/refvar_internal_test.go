package refvar

import (
	"testing"

	"sigs.k8s.io/kustomize/kyaml/yaml"
)

// A null field resolves to no value. Replacing a var with it must keep the node
// null rather than asserting a string on a nil interface, which panicked.
func TestUpdateNodeValueNull(t *testing.T) {
	node := yaml.NewStringRNode("stale").YNode()

	updateNodeValue(node, nil)

	if node.Tag != yaml.NodeTagNull {
		t.Fatalf("tag = %q, want %q", node.Tag, yaml.NodeTagNull)
	}
	if node.Value != "null" {
		t.Fatalf("value = %q, want %q", node.Value, "null")
	}
}
