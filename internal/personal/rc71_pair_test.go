package personal

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Use verified local output of Personal release:verify-source. The GitHub
// envelope is synthetic. The test only reads bytes, never installing or
// running the ZIP. Release notes are not admission inputs.
func TestRC71LocalPair(t *testing.T) {
	dir, sha := os.Getenv("SIAAS_TEST_PERSONAL_DIR"), os.Getenv("SIAAS_TEST_PERSONAL_SHA")
	if dir == "" && sha == "" {
		t.Skip("requires local Personal release artifacts and expected commit")
	}
	if !filepath.IsAbs(dir) || len(sha) != 40 {
		t.Fatal("expected absolute directory and full Personal commit")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("cannot read artifacts: %v", err)
	}
	var version string
	for _, entry := range entries {
		name := entry.Name()
		if !strings.HasSuffix(name, "-source.zip") {
			continue
		}
		prefix, ok := strings.CutPrefix(name, "SIAAS-Personal-")
		v := strings.TrimSuffix(prefix, "-source.zip")
		if version != "" || !ok || !isolatedRelease(v) {
			t.Fatalf("ambiguous or unsupported source: %s", name)
		}
		version = v
	}
	if version == "" {
		t.Fatal("missing Personal source")
	}
	want := 12
	if linuxOnlyRelease(version) {
		want = 8
	}
	if len(entries) != want {
		t.Fatalf("expected %d artifacts, got %d", want, len(entries))
	}
	c, content, releases := fixtures(t, version)
	clear(content) // No fallback to synthetic assets or tag metadata.
	r := releases[0]
	r.Assets = nil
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
		if linuxOnlyRelease(version) && platform == "win32" {
			assertCode(t, err, "unsupported_platform")
			t.Log("Linux-only release refused Windows selection")
			continue
		}
		if err != nil {
			t.Fatal(platform, err)
		}
		if report.Version != version || report.runtimeSpec.Version != version || report.runtimeSpec.Platform != platform ||
			!report.SourceVerified || report.Commit != sha || report.RuntimeProvisioned || report.Compatible != (platform == "linux") {
			t.Fatalf("unexpected pairing on %s", platform)
		}
		if (version == rc8Version || linuxOnlyRelease(version)) && platform == "linux" {
			checkIsolatedPreflight(t, report)
		}
		t.Logf("%s x64: verified %s %s compatible=%v", platform, sha, report.SourceSHA256, report.Compatible)
	}

	// Prove the pair is bound to the expected tag commit and archive bytes.
	tagURL := api + "/git/ref/tags/" + r.Tag
	tag := content[tagURL]
	other := strings.Repeat("a", 40)
	if other == sha {
		other = strings.Repeat("b", 40)
	}
	content[tagURL] = []byte(strings.Replace(string(tag), sha, other, 1))
	selection := Selection{version, "candidate", "linux", "x64"}
	_, err = c.Audit(context.Background(), selection)
	assertCode(t, err, "integrity_error")
	content[tagURL] = tag
	source := content[releaseBase+"download/"+r.Tag+"/SIAAS-Personal-"+version+"-source.zip"]
	source[len(source)/2] ^= 1
	_, err = c.Audit(context.Background(), selection)
	assertCode(t, err, "integrity_error")
}
