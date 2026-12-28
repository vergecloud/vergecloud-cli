// Code generated from the OpenAPI spec. DO NOT EDIT.

package cdn

import "testing"

// Command panics when two operations map to the same command or flag.
func TestCommandTree(t *testing.T) {
	if !Command(nil).HasSubCommands() {
		t.Fatal("no commands generated")
	}
}
