package github

import (
	"testing"
)

func TestHasRepoFileChecksMultipleGroups(t *testing.T) {
	root := []contentResponse{{Name: "README.md", Type: "file"}}
	github := []contentResponse{{Name: "SECURITY.md", Type: "file"}}

	if !hasRepoFile([]string{"security.md"}, root, github) {
		t.Fatal("expected SECURITY.md to be detected")
	}
}
