package personal

import (
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestRC8RootAndOverrides(t *testing.T) {
	u, err := user.Current()
	if err != nil {
		t.Fatal(err)
	}
	const version = "1.1.0-rc.8"
	root, err := ReleaseRoot("candidate", version)
	if err != nil || root != filepath.Join(u.HomeDir, ".siaas-personal-1.1.0-rc.8") {
		t.Fatal("wrong isolated home", err)
	}
	if runtime.GOOS == "linux" {
		wrong := *u
		wrong.HomeDir = t.TempDir()
		if verifyAccountHome(&wrong) == nil {
			t.Fatal("account home substitution accepted")
		}
	}
	if _, err := ReleaseRoot("stable", version); err == nil {
		t.Fatal("stable accepted")
	}
	for _, v := range []string{"1.1.0-rc.08", "1.1.0-rc.8.0", "1.1.0-rc.8.1", "1.1.0-rc.80", "1.1.0", "v1.1.0-rc.8"} {
		if isolatedRelease(v) {
			t.Fatal("non-exact release admitted", v)
		}
	}
	for _, v := range []string{isolatedVersion, rc72Version, rc721Version} {
		prior, err := ReleaseRoot("candidate", v)
		if err != nil || prior == root || filepath.Base(prior) != ".siaas-personal-"+v {
			t.Fatal("prior release isolation", v)
		}
	}
	for _, key := range []string{"HOME", "SIAAS_INSTALL_DIR", "SIAAS_DATA_DIR"} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, t.TempDir())
			if _, err := ReleaseRoot("candidate", version); err == nil {
				t.Fatal("accepted path override")
			}
		})
	}
}

// Exercise the post-audit preflight on an isolated directory without
// pretending this machine is an eligible Ubuntu desktop.
func checkIsolatedPreflight(t *testing.T, r *Report) {
	t.Helper()
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(home, ".siaas-personal-"+r.Version)
	check := func(command string, report *Report) error { return checkFreshInstall(command, report, root, root) }
	if err := check("install", r); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		t.Fatal("preflight created a directory")
	}
	prior := filepath.Join(home, ".siaas-personal-"+rc721Version)
	if checkFreshInstall("install", r, prior, prior) == nil {
		t.Fatal("prior release root accepted")
	}
	if checkFreshInstall("install", r, root, root+"-other") == nil {
		t.Fatal("alternate root")
	}
	for _, cmd := range []string{"update", "rollback", "uninstall"} {
		if check(cmd, r) == nil {
			t.Fatal("accepted", cmd)
		}
	}
	for _, change := range []func(*Report){
		func(b *Report) { b.source = []byte("tampered") },
		func(b *Report) { b.SourceVerified = false },
		func(b *Report) { b.runtimeSpec.Version = rc721Version },
		func(b *Report) { b.runtimeSpec.Platform = "win32" },
		func(b *Report) { b.runtimeSpec.Runtime.URL += "?override" },
		func(b *Report) { b.runtimeSpec.Runtime.SHA256 = isolatedWindowsSHA256 },
		func(b *Report) { b.runtimeSpec.Runtime.Name = "other.tar.gz" },
	} {
		bad := *r
		change(&bad)
		if check("install", &bad) == nil {
			t.Fatal("tampered input accepted")
		}
	}
	if _, err := candidateRootIn(home); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if check("install", r) == nil {
		t.Fatal("empty root accepted")
	}
	if _, err := candidateRootIn(home); err == nil {
		t.Fatal("ambiguous channel removal")
	}
	if err := os.Mkdir(filepath.Join(root, "profile"), 0700); err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(root, "profile", "sentinel")
	if err := os.WriteFile(marker, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if check("install", r) == nil {
		t.Fatal("existing profile accepted")
	}
	for _, cmd := range []string{"install", "update", "rollback", "uninstall"} {
		if NewClient().Execute(context.Background(), cmd, r, root, io.Discard) == nil || r.Operation != nil || r.RuntimeProvisioned {
			t.Fatal("unexpected effect", cmd)
		}
	}
	if b, err := os.ReadFile(marker); err != nil || string(b) != "original" {
		t.Fatal("changed profile")
	}
	if names, err := os.ReadDir(root); err != nil || len(names) != 1 {
		t.Fatal("adopted existing root")
	}
}

func TestRC8ReservedLeaf(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("Linux x64 lifecycle guard")
	}
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(home, ".siaas-personal-1.1.0-rc.8")
	// A non-isolated release must not create even the first ownership file.
	for _, cmd := range []string{"install", "update", "uninstall"} {
		r := &Report{Version: "1.0.0", Channel: "stable", Compatible: true, source: []byte("fixture")}
		err := NewClient().Execute(context.Background(), cmd, r, root, io.Discard)
		if err == nil || !strings.Contains(err.Error(), "transitions") || r.Operation != nil || r.RuntimeProvisioned {
			t.Fatal("reserved leaf guard", cmd, err)
		}
		if _, err := os.Lstat(root); !os.IsNotExist(err) {
			t.Fatal("created reserved root")
		}
	}
	if err := os.Symlink(filepath.Join(home, "missing"), root); err != nil {
		t.Fatal(err)
	}
	if _, err := candidateRootIn(home); err == nil {
		t.Fatal("ignored dangling link")
	}
}

func TestRC8ProfileBinding(t *testing.T) {
	home, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(home, ".siaas-personal-1.1.0-rc.8")
	profile := filepath.Join(root, "profile")
	if err := os.MkdirAll(profile, 0700); err != nil {
		t.Fatal(err)
	}
	id := "00000000-0000-4000-8000-000000000001"
	binding := encoded(map[string]any{"profile": profile, "attempt": strings.Repeat("a", 64), "binding": map[string]string{"root": root, "id": id, "version": rc8Version}})
	owner := map[string]string{"root": root, "id": id, "version": rc8Version, "digest": fmt.Sprintf("%x", sha256.Sum256(binding))}
	write := func() {
		t.Helper()
		if err := os.WriteFile(filepath.Join(profile, ".rc71-owner.json"), encoded(owner), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if verifyFresh(root, binding, rc8Version) == nil {
		t.Fatal("missing owner")
	}
	write()
	if err := verifyFresh(root, binding, rc8Version); err != nil {
		t.Fatal(err)
	}
	if verifyFresh(root, binding, rc721Version) == nil {
		t.Fatal("cross-release reuse")
	}
	for k, v := range map[string]string{"version": rc721Version, "root": home, "id": "different", "digest": strings.Repeat("0", 64)} {
		old := owner[k]
		owner[k] = v
		write()
		if verifyFresh(root, binding, rc8Version) == nil {
			t.Fatal("invalid owner accepted", k)
		}
		owner[k] = old
	}
}
