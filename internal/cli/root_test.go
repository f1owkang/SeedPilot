package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/seedpilot/seedpilot/internal/cli"
)

func TestVersionCommandPrintsVersion(t *testing.T) {
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"version"})
	if err := root.Execute(); err != nil {
		t.Fatalf("execute version: %v", err)
	}
	if !strings.Contains(out.String(), "seedpilot dev") {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestVersionOutputContainsCommit(t *testing.T) {
	var out bytes.Buffer
	root := cli.NewRootCmd()
	root.SetOut(&out)
	root.SetArgs([]string{"version"})
	if err := root.Execute(); err != nil {
		t.Fatalf("execute version: %v", err)
	}
	if !strings.Contains(out.String(), "(none)") {
		t.Fatalf("commit missing in output: %q", out.String())
	}
}
