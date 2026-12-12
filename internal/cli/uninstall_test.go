package cli

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/siaas-software/siaas-cli/internal/personal"
)

func TestAmbiguousCandidateUninstall(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.Mkdir(filepath.Join(home, ".siaas-personal-1.1.0-rc.7.1"), 0700); err != nil {
		t.Fatal(err)
	}
	args := []string{"uninstall", "personal", "--rc", "--yes", "--json"}
	if code := Run(args, os.Stdout, io.Discard); code == 0 {
		t.Error("false success on isolated root")
	}
	legacy, err := personal.ManagedRoot("candidate")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	code := runLifecycle(args, io.Discard, io.Discard, nil, func(_ context.Context, _ string, _ *personal.Report, root string, _ io.Writer) error {
		t.Errorf("wrong target routed to executor: %s", root)
		return nil
	})
	if code == 0 {
		t.Fatal("uninstall must fail closed")
	}
}
