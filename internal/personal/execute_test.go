package personal

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"testing"
)

func TestExecutionFailsBeforeWritesWithoutCapability(t *testing.T) {
	root := filepath.Join(t.TempDir(), "absent")
	for _, command := range []string{"install", "update", "rollback"} {
		report := &Report{Operation: &OperationReceipt{Status: "completed"}, RuntimeProvisioned: true}
		if NewClient().Execute(context.Background(), command, report, root, io.Discard) == nil {
			t.Fatal("missing capability accepted")
		}
		if report.Operation != nil || report.RuntimeProvisioned {
			t.Fatal("early refusal retained stale operation metadata")
		}
	}
	if _, e := os.Stat(root); !os.IsNotExist(e) {
		t.Fatal("root written")
	}
}
func TestUninstallDoesNotAdoptUnknownRoot(t *testing.T) {
	root := t.TempDir()
	p := filepath.Join(root, "unrelated")
	os.WriteFile(p, []byte("preserve"), 0600)
	for _, report := range []*Report{nil, {Channel: "stable"}} {
		if NewClient().Execute(context.Background(), "uninstall", report, root, io.Discard) == nil {
			t.Fatal("adopted unknown root")
		}
	}
	b, e := os.ReadFile(p)
	if e != nil || string(b) != "preserve" {
		t.Fatal("data lost")
	}
}
func TestSymlinkAncestorRejected(t *testing.T) {
	base := t.TempDir()
	link := filepath.Join(base, "link")
	if e := os.Symlink(t.TempDir(), link); e != nil {
		t.Skip("host cannot create test symlink")
	}
	if privatePath(filepath.Join(link, "child")) == nil {
		t.Fatal("symlink accepted")
	}
}
func TestBoundedDiagnostics(t *testing.T) {
	b := &boundedLog{writer: io.Discard, remaining: 1}
	if n, e := b.Write([]byte("abc")); n != 3 || e != nil || b.remaining != 0 {
		t.Fatal(n, e)
	}
}

func TestUninstallDoesNotCompareAnAbsentReleaseVersion(t *testing.T) {
	root := t.TempDir()
	// The stable fixture reaches runtime validation even when a temporary
	// candidate path is refused earlier by the account guard.
	for _, channel := range []string{"candidate", "stable"} {
		owner, _ := json.Marshal(ownership{1, "siaas.personal.first-party-m2", root, channel})
		os.WriteFile(filepath.Join(root, "cli-owner.json"), owner, 0600)
		os.WriteFile(filepath.Join(root, "current.json"), []byte(`{"version":"1.1.1-rc.2","folder":"1.1.1-rc.2-1","cliManaged":1,"runtime":{"node":"/outside"}}`), 0600)
		// A malformed installed runtime must return an error, never panic in semver.
		if e := NewClient().Execute(context.Background(), "uninstall", &Report{Channel: channel}, root, io.Discard); e == nil {
			t.Fatal("invalid runtime accepted")
		}
	}
}

// A completed real installation gets a receipt only if persisted active state
// and the private Node binary are present and independently hash-verified.
func TestVerifiedLifecycleOperationReceipts(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "candidate")
	node := filepath.Join(root, "runtimes", "node")
	if err := os.MkdirAll(filepath.Dir(node), 0700); err != nil {
		t.Fatal(err)
	}
	binary := []byte("disposable-private-node-binary")
	if err := os.WriteFile(node, binary, 0700); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(binary)
	version := "1.1.0-rc.4"
	state := map[string]any{
		"version":    version,
		"folder":     "1.1.0-rc.4-verified",
		"cliManaged": 1,
		"runtime": map[string]any{
			"node":         node,
			"binarySha256": hex.EncodeToString(sum[:]),
		},
	}
	data, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	current := filepath.Join(root, "current.json")
	if err := os.WriteFile(current, data, 0600); err != nil {
		t.Fatal(err)
	}
	for _, command := range []string{"install", "update"} {
		report := &Report{Version: version, Channel: "candidate", Compatible: true}
		if err := finishOperation(root, command, report); err != nil {
			t.Fatalf("%s verification: %v", command, err)
		}
		if !report.RuntimeProvisioned || report.Operation == nil ||
			report.Operation.Command != command || report.Operation.Status != "completed" ||
			!report.Operation.Installed || !report.Operation.RuntimeProvisioned {
			t.Fatalf("%s missing truthful receipt: %+v", command, report)
		}
	}
	// An installed generation under a different release cannot be reported
	// as a successful operation merely because a source audit passed.
	wrong := &Report{Version: "1.1.0-rc.3"}
	if err := finishOperation(root, "install", wrong); err == nil || wrong.Operation != nil || wrong.RuntimeProvisioned {
		t.Fatal("wrong installed version was accepted")
	}
	if err := os.WriteFile(node, []byte("tampered"), 0700); err != nil {
		t.Fatal(err)
	}
	tampered := &Report{Version: version}
	if err := finishOperation(root, "install", tampered); err == nil || tampered.Operation != nil || tampered.RuntimeProvisioned {
		t.Fatal("tampered private runtime was accepted")
	}
	// Uninstall cannot claim completion while active metadata still exists.
	stillActive := &Report{Channel: "candidate"}
	if err := finishOperation(root, "uninstall", stillActive); err == nil || stillActive.Operation != nil {
		t.Fatal("active install was incorrectly reported removed")
	}
	if err := os.Remove(current); err != nil {
		t.Fatal(err)
	}
	// Missing active registration alone is insufficient: retained runtime
	// files must prevent a false completed-uninstall receipt.
	partial := &Report{Channel: "candidate"}
	if err := finishOperation(root, "uninstall", partial); err == nil || partial.Operation != nil {
		t.Fatal("incomplete owned-runtime cleanup accepted")
	}
	if err := os.RemoveAll(filepath.Join(root, "runtimes")); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		uninstalled := &Report{Channel: "candidate"}
		if err := finishOperation(root, "uninstall", uninstalled); err != nil {
			t.Fatal(err)
		}
		if uninstalled.Operation == nil || uninstalled.Operation.Status != "completed" ||
			uninstalled.Operation.Command != "uninstall" || uninstalled.Operation.Installed ||
			uninstalled.Operation.RuntimeProvisioned || uninstalled.RuntimeProvisioned {
			t.Fatal("repeated uninstall reported an installed runtime")
		}
	}
}

func TestVerifiedReceiptRejectsRuntimeLinks(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "candidate")
	if err := os.MkdirAll(root, 0700); err != nil {
		t.Fatal(err)
	}
	external := t.TempDir()
	if err := os.WriteFile(filepath.Join(external, "node"), []byte("external"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(external, filepath.Join(root, "runtimes")); err != nil {
		t.Skip("host cannot create test symlinks")
	}
	b := sha256.Sum256([]byte("external"))
	state := map[string]any{
		"version":    "1.1.0-rc.4",
		"folder":     "1.1.0-rc.4-verified",
		"cliManaged": 1,
		"runtime": map[string]any{
			"node":         filepath.Join(root, "runtimes", "node"),
			"binarySha256": hex.EncodeToString(b[:]),
		},
	}
	data, err := json.Marshal(state)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "current.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	r := &Report{Version: "1.1.0-rc.4"}
	if err := finishOperation(root, "install", r); err == nil || r.Operation != nil {
		t.Fatal("linked runtime ancestry accepted")
	}
}

func TestInstallCannotBypassUpdateCompatibility(t *testing.T) {
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("Personal mutations supported only on Linux x64")
	}
	root := t.TempDir()
	owner, err := json.Marshal(ownership{1, "siaas.personal.first-party-m2", root, "candidate"})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "cli-owner.json"), owner, 0600); err != nil {
		t.Fatal(err)
	}
	current := []byte(`{"version":"1.1.0-rc.4","folder":"rc4","cliManaged":1}`)
	if err := os.WriteFile(filepath.Join(root, "current.json"), current, 0600); err != nil {
		t.Fatal(err)
	}
	r := &Report{Version: "1.1.0-rc.5", Channel: "candidate", Compatible: true, source: []byte("not downloaded")}
	err = NewClient().Execute(context.Background(), "install", r, root, io.Discard)
	if err == nil || err.Error() != "newer release requires explicit update" {
		t.Fatalf("expected update refusal before provisioning, got %v", err)
	}
	after, err := os.ReadFile(filepath.Join(root, "current.json"))
	if err != nil || string(after) != string(current) || r.Operation != nil {
		t.Fatal("refused install changed active state or emitted receipt")
	}
	if _, err := os.Stat(filepath.Join(root, "runtimes")); !os.IsNotExist(err) {
		t.Fatal("refused install attempted runtime provisioning")
	}
}

func TestFreshOnlyRefusesPartialAndPriorRoots(t *testing.T) {
	for _, cmd := range []string{"install", "update", "uninstall"} {
		root := filepath.Join(t.TempDir(), isolatedLeaf)
		if err := os.MkdirAll(filepath.Join(root, "profile"), 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "profile", "marker")
		if err := os.WriteFile(path, []byte("existing"), 0600); err != nil {
			t.Fatal(err)
		}
		report := &Report{Version: isolatedVersion, Channel: "candidate", Compatible: true, source: []byte("invalid")}
		if NewClient().Execute(context.Background(), cmd, report, root, io.Discard) == nil {
			t.Fatal("unexpected success")
		}
		names, _ := os.ReadDir(root)
		if data, err := os.ReadFile(path); err != nil || string(data) != "existing" || len(names) != 1 {
			t.Fatal("root mutated")
		}
	}
}
func TestReleaseRootIsolation(t *testing.T) {
	candidate, err := ReleaseRoot("candidate", isolatedVersion)
	if err != nil {
		t.Fatal(err)
	}
	for _, channel := range []string{"candidate", "stable"} {
		old, _ := ManagedRoot(channel)
		if candidate == old || filepath.Base(candidate) != isolatedLeaf {
			t.Fatal("wrong root")
		}
	}
	t.Setenv("HOME", t.TempDir())
	if _, err := ReleaseRoot("candidate", isolatedVersion); err == nil {
		t.Fatal("accepted home override")
	}
}

func TestRemovalAccountRequiresUniqueRecord(t *testing.T) {
	u := &user.User{Uid: "1000", Gid: "100", Username: "test", HomeDir: "/home/test"}
	line := "test:x:1000:100:Test:/home/test:/bin/sh\n"
	if !accountMatches(u, []byte("# comment\nother:x:20:20::/other:/bin/sh\n"+line)) {
		t.Fatal("valid record rejected")
	}
	for _, value := range []string{"", line + line, "test:x:1000:100", "test:x:1000:100::/other:/bin/sh", "other:x:1000:100::/home/test:/bin/sh"} {
		if accountMatches(u, []byte(value)) {
			t.Fatal("accepted uncertain identity")
		}
	}
}

func TestRemovalRechecksAtExecution(t *testing.T) {
	// Simulate HOME changing after selection. No caller-supplied root may
	// bypass the check, even on the absent-root receipt path.
	home := t.TempDir()
	t.Setenv("HOME", home)
	root := channelRoot(home, "candidate")
	report := &Report{Channel: "candidate", Operation: &OperationReceipt{Status: "completed"}, RuntimeProvisioned: true}
	if err := NewClient().Execute(context.Background(), "uninstall", report, root, io.Discard); err == nil || report.Operation != nil || report.RuntimeProvisioned {
		t.Fatal("stale removal receipt")
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		t.Fatal("unexpected legacy directory")
	}
}

func TestRC71LinuxDesktopAdmission(t *testing.T) {
	for _, value := range []string{"ID=ubuntu\nVERSION_ID=22.04\n", "ID=\"ubuntu\"\nVERSION_ID=\"22.04\"\n"} {
		if !ubuntu2204(value) {
			t.Fatal("Ubuntu 22.04 rejected")
		}
	}
	for _, value := range []string{"", "ID=ubuntu\nVERSION_ID=24.04\n", "ID=debian\nVERSION_ID=22.04\n", "ID=ubuntu\nVERSION_ID=22.04\nVERSION_ID=24.04\n", "ID=ubuntu\n", "ID=ubuntu\nVERSION_ID=$(touch forbidden)\n"} {
		if ubuntu2204(value) {
			t.Fatal("unsupported OS identity admitted")
		}
	}
	if requireRC71LinuxDesktop() != nil {
		root := filepath.Join(t.TempDir(), isolatedLeaf)
		report := &Report{Version: isolatedVersion, Channel: "candidate", Compatible: true, source: []byte("fixture")}
		err := NewClient().Execute(context.Background(), "install", report, root, io.Discard)
		if err == nil || report.Operation != nil || report.RuntimeProvisioned {
			t.Fatal("unsupported host accepted")
		}
		if _, err := os.Lstat(root); !os.IsNotExist(err) {
			t.Fatal("unsupported host created root")
		}
	}
}

func TestRC72SeparateHomeAndNoTransition(t *testing.T) {
	current, err := ReleaseRoot("candidate", rc72Version)
	if err != nil {
		t.Fatal(err)
	}
	prior, err := ReleaseRoot("candidate", isolatedVersion)
	if err != nil || current == prior || filepath.Base(current) != ".siaas-personal-1.1.0-rc.7.2" {
		t.Fatal("candidate roots are not isolated")
	}
	if _, err := ReleaseRoot("stable", rc72Version); err == nil {
		t.Fatal("stable accepted")
	}
	for _, cmd := range []string{"install", "update", "uninstall"} {
		root := filepath.Join(t.TempDir(), filepath.Base(current))
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
		report := &Report{Version: rc72Version, Channel: "candidate", Compatible: true, source: []byte("invalid")}
		if NewClient().Execute(context.Background(), cmd, report, root, io.Discard) == nil {
			t.Fatal("accepted", cmd)
		}
		if names, err := os.ReadDir(root); err != nil || len(names) != 0 {
			t.Fatal("changed root", cmd)
		}
	}
}

func TestRC721SeparateHomeAndNoTransition(t *testing.T) {
	current, err := ReleaseRoot("candidate", rc721Version)
	if err != nil {
		t.Fatal(err)
	}
	prior, err := ReleaseRoot("candidate", rc72Version)
	if err != nil || current == prior || filepath.Base(current) != ".siaas-personal-1.1.0-rc.7.2.1" {
		t.Fatal("candidate roots are not isolated")
	}
	if _, err := ReleaseRoot("stable", rc721Version); err == nil {
		t.Fatal("stable accepted")
	}
	for _, cmd := range []string{"install", "update", "uninstall"} {
		root := filepath.Join(t.TempDir(), filepath.Base(current))
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
		report := &Report{Version: rc721Version, Channel: "candidate", Compatible: true, source: []byte("invalid")}
		if NewClient().Execute(context.Background(), cmd, report, root, io.Discard) == nil {
			t.Fatal("accepted", cmd)
		}
		if names, err := os.ReadDir(root); err != nil || len(names) != 0 {
			t.Fatal("changed root", cmd)
		}
	}
}
