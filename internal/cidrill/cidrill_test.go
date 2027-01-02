// Package cidrill holds a test that fails on purpose in GitHub Actions.
package cidrill

import (
	"os"
	"testing"
)

func TestFailsInGitHubActions(t *testing.T) {
	if _, ok := os.LookupEnv("GITHUB_ACTIONS"); ok {
		t.Fatal("cidrill: intentional failure: this runs in CI")
	}
}
