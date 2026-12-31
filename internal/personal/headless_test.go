package personal

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestHeadlessIntegrity(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("no lifecycle")
	}
	home := t.TempDir()
	root := filepath.Join(home, ".siaas-personal-"+rc91Version)
	for _, file := range []string{"current.json", ".operation-lock", ".cli-lock"} {
		if err := os.MkdirAll(root, 0700); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, file)
		if err := os.WriteFile(path, []byte(`{"version":"1.1.0-rc.8"}`), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := installed(home); err == nil {
			t.Fatal("partial or prior installation")
		}
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
	}
	p := filepath.Join(root, "test")
	data := []byte("private")
	d := fmt.Sprintf("%x", sha256.Sum256(data))
	if err := os.WriteFile(p, data, 0600); err != nil {
		t.Fatal(err)
	}
	if !checkedDigest(home, p, 64, d) || checkedDigest(home, p, 3, d) || checkedDigest(home, p, 64, "bad") {
		t.Fatal("integrity gate")
	}
	if runtime.GOOS == "linux" {
		if err := os.Chmod(p, 0666); err != nil {
			t.Fatal(err)
		}
		if checkedDigest(home, p, 64, d) {
			t.Fatal("unsafe mode")
		}
		if err := os.Chmod(p, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(p, p+".link"); err != nil {
			t.Fatal(err)
		}
		if checkedDigest(home, p+".link", 64, d) {
			t.Fatal("symlink")
		}
		if err := os.Link(p, p+".alias"); err != nil {
			t.Fatal(err)
		}
		if checkedDigest(home, p, 64, d) {
			t.Fatal("hard link")
		}
	}
	key := make([]byte, 32)
	if err := os.WriteFile(filepath.Join(root, ".install-key"), key, 0600); err != nil {
		t.Fatal(err)
	}
	for _, phase := range []string{"ready", "done"} {
		document, err := json.Marshal(map[string]any{"phase": phase, "receipt": d, "schema": 1, "proof": map[string]string{"root": root, "id": "synthetic", "version": rc91Version}})
		if err != nil {
			t.Fatal(err)
		}
		sig := hmac.New(sha256.New, key)
		sig.Write(document)
		path := filepath.Join(root, ".install.json")
		write := func(mac string) {
			raw, err := json.Marshal(map[string]any{"mac": mac, "data": json.RawMessage(document)})
			if err != nil || os.WriteFile(path, raw, 0600) != nil {
				t.Fatal("journal")
			}
		}
		write(fmt.Sprintf("%x", sig.Sum(nil)))
		if journalOK(home, root, "synthetic", d, rc95Version) {
			t.Fatal("cross-release journal accepted")
		}
		if journalOK(home, root, "synthetic", d, rc91Version) != (phase == "done") || journalOK(home, root, "other", d, rc91Version) || journalOK(home, root, "synthetic", "other", rc91Version) {
			t.Fatal("journal binding")
		}
		write("00")
		if journalOK(home, root, "synthetic", d, rc91Version) {
			t.Fatal("invalid mac")
		}
	}
}

func TestInstanceSelection(t *testing.T) {
	home := t.TempDir()
	a, e := instanceRoot(home, "primary", rc91Version)
	b, err := instanceRoot(home, "secondary", rc91Version)
	if e != nil || err != nil || a == b || b != a+"-secondary" || filepath.Base(a) != ".siaas-personal-1.1.0-rc.9.1" {
		t.Fatal("roots")
	}
	for _, bad := range []string{"", "other", "Secondary", "../profile", b, "primary/"} {
		if _, e := instanceRoot(home, bad, rc91Version); e == nil {
			t.Fatal("unsafe selector")
		}
	}
	if e := os.Mkdir(b, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := candidateRootIn(home); e == nil {
		t.Fatal("ambiguous channel removal")
	}
	if _, e := installedInstance(home, "primary"); e == nil {
		t.Fatal("implicit fallback")
	}
	if _, e := os.Lstat(a); !os.IsNotExist(e) {
		t.Fatal("implicit provisioning")
	}
}

func TestRC95VersionBoundSlots(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux only")
	}
	for _, instance := range []string{"primary", "secondary"} {
		home := t.TempDir()
		for _, version := range []string{rc95Version, rc91Version} {
			root, e := instanceRoot(home, instance, version)
			if e != nil || os.Mkdir(root, 0700) != nil {
				t.Fatal("root")
			}
			if v, e := slotVersion(home, instance); e != nil || v != version {
				t.Fatal("selection")
			}
			if _, e := candidateRootIn(home); e == nil {
				t.Fatal("unsafe channel removal")
			}
			if _, e := installedInstance(home, instance); e == nil {
				t.Fatal("partial root")
			}
			if e := os.Remove(root); e != nil {
				t.Fatal(e)
			}
		}
		a, _ := instanceRoot(home, instance, rc91Version)
		b, _ := instanceRoot(home, instance, rc95Version)
		if os.Mkdir(a, 0700) != nil || os.Mkdir(b, 0700) != nil {
			t.Fatal("fixture")
		}
		if _, e := slotVersion(home, instance); e == nil {
			t.Fatal("ambiguous roots")
		}
		if os.Remove(b) != nil || os.Symlink("missing", b) != nil {
			t.Fatal("fixture")
		}
		if _, e := slotVersion(home, instance); e == nil {
			t.Fatal("dangling link")
		}
	}
	for _, v := range []string{"1.1.0-rc.9.4", "1.1.0-rc.9.6", rc95Version + "-secondary", "../profile"} {
		if isolatedRelease(v) || linuxOnlyRelease(v) {
			t.Fatal("unreviewed version")
		}
		if _, e := instanceRoot("", "primary", v); e == nil {
			t.Fatal("unreviewed path")
		}
	}
}
