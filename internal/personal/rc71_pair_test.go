package personal

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Use the complete verified output of Personal release:verify-source. Only the
// GitHub envelope is synthetic. Read all artifact bytes, including SHA256SUMS.txt,
// from disk and keep the transport offline. Never install or run the ZIP.
func TestRC71LocalPair(t *testing.T) {
	dir, sha := os.Getenv("SIAAS_TEST_PERSONAL_DIR"), os.Getenv("SIAAS_TEST_PERSONAL_SHA")
	if dir == "" && sha == "" {
		t.Skip("requires local Personal release artifacts and expected commit")
	}
	if !filepath.IsAbs(dir) || len(sha) != 40 {
		t.Fatal("expected absolute directory and full Personal commit")
	}
	version := isolatedVersion
	if _, err := os.Stat(filepath.Join(dir, "SIAAS-Personal-"+rc72Version+"-source.zip")); err == nil {
		version = rc72Version
	}
	if _, err := os.Stat(filepath.Join(dir, "SIAAS-Personal-"+rc721Version+"-source.zip")); err == nil {
		version = rc721Version
	}
	c, content, releases := fixtures(t, version)
	r := releases[0]
	r.Assets = nil
	entries, err := os.ReadDir(dir)
	if err != nil || len(entries) != 12 {
		t.Fatalf("expected 12 artifacts: %v", err)
	}
	for i, entry := range entries {
		if !entry.Type().IsRegular() {
			t.Fatal(entry.Name())
		}
		name := entry.Name()
		data, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		a := Asset{ID: int64(i + 1), Name: name, URL: releaseBase + "download/" + r.Tag + "/" + name, Size: int64(len(data)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256(data))}
		r.Assets = append(r.Assets, a)
		content[a.URL] = data
	}
	content[api+"/releases/tags/"+r.Tag] = encoded(r)
	content[api+"/git/ref/tags/"+r.Tag] = []byte(fmt.Sprintf(`{"ref":"refs/tags/%s","object":{"type":"commit","sha":"%s"}}`, r.Tag, sha))
	for _, platform := range []string{"linux", "win32"} {
		report, err := c.Audit(context.Background(), Selection{version, "candidate", platform, "x64"})
		if err != nil {
			t.Fatal(platform, err)
		}
		if !report.SourceVerified || report.Commit != sha || report.RuntimeProvisioned || report.Compatible != (platform == "linux") {
			t.Fatalf("unexpected pairing on %s", platform)
		}
		t.Logf("%s x64: verified %s %s compatible=%v", platform, sha, report.SourceSHA256, report.Compatible)
	}
}
