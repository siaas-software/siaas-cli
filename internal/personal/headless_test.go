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
		if journalOK(home, root, "synthetic", d) != (phase == "done") || journalOK(home, root, "other", d) || journalOK(home, root, "synthetic", "other") {
			t.Fatal("journal binding")
		}
		write("00")
		if journalOK(home, root, "synthetic", d) {
			t.Fatal("invalid mac")
		}
	}
}

func TestInstanceSelection(t *testing.T) {
	home := t.TempDir()
	a, e := instanceRoot(home, "primary")
	b, err := instanceRoot(home, "secondary")
	if e != nil || err != nil || a == b || b != a+"-secondary" || filepath.Base(a) != ".siaas-personal-1.1.0-rc.9.1" {
		t.Fatal("roots")
	}
	for _, bad := range []string{"", "other", "Secondary", "../profile", b, "primary/"} {
		if _, e := instanceRoot(home, bad); e == nil {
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
