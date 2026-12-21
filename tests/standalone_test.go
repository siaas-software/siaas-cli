package tests

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var binary, root string

func TestMain(m *testing.M) {
	var err error
	// macOS exposes /var through a symlink. Canonicalize only test temp storage;
	// the production installer's refusal of symlink paths stays unchanged.
	if runtime.GOOS == "darwin" {
		resolved, e := filepath.EvalSymlinks(os.TempDir())
		if e != nil {
			panic(e)
		}
		if e = os.Setenv("TMPDIR", resolved); e != nil {
			panic(e)
		}
	}
	root, err = filepath.Abs("..")
	if err != nil {
		panic(err)
	}
	dir, err := os.MkdirTemp("", "siaas-cli-standalone-")
	if err != nil {
		panic(err)
	}
	binary = filepath.Join(dir, "siaas-cli_0.3.0_"+runtime.GOOS+"_"+runtime.GOARCH)
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	goTool := filepath.Join(runtime.GOROOT(), "bin", "go")
	if runtime.GOOS == "windows" {
		goTool += ".exe"
	}
	cmd := exec.Command(goTool, "run", "./tools/build", "-out", dir)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off", "GOTELEMETRY=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		fmt.Fprintln(os.Stderr, string(out), err)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

func TestNativePlatformAndReleaseContract(t *testing.T) {
	t.Logf("Native test process: %s/%s; compiler %s", runtime.GOOS, runtime.GOARCH, runtime.Version())
	for key, actual := range map[string]string{"SIAAS_EXPECTED_OS": runtime.GOOS, "SIAAS_EXPECTED_ARCH": runtime.GOARCH} {
		if expected := os.Getenv(key); expected != "" && expected != actual {
			t.Fatalf("%s: expected %s, got %s", key, expected, actual)
		}
	}
	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	name := filepath.Base(binary)
	manifest, err := os.ReadFile(filepath.Join(filepath.Dir(binary), "cli-release-v1.txt"))
	if err != nil {
		t.Fatal(err)
	}
	expected := fmt.Sprintf("siaas-cli-release-v1 0.3.0\n%s %s %s %x %d\n", runtime.GOOS, runtime.GOARCH, name, sha256.Sum256(data), len(data))
	if string(manifest) != expected {
		t.Fatalf("release manifest mismatch: %s", manifest)
	}
	sums, err := os.ReadFile(filepath.Join(filepath.Dir(binary), "SHA256SUMS"))
	if err != nil {
		t.Fatal(err)
	}
	expectedSums := fmt.Sprintf("%x  %s\n", sha256.Sum256(data), name)
	for _, file := range []struct{ name, source string }{
		{"LICENSE", "LICENSE"},
		{"GO-LICENSE.txt", "internal/cli/NOTICE.txt"},
		{"README.md", "README.md"},
	} {
		want := readText(t, filepath.Join(root, file.source))
		if got := readText(t, filepath.Join(filepath.Dir(binary), file.name)); got != want {
			t.Fatalf("release asset differs from %s", file.source)
		}
		expectedSums += fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(want)), file.name)
	}
	if string(sums) != expectedSums {
		t.Fatal("checksum list mismatch")
	}
	t.Logf("Verified native release: %s; bytes=%d; SHA256=%x", name, len(data), sha256.Sum256(data))
}

func readText(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		t.Fatalf("empty or unreadable %s: %v", path, err)
	}
	return string(b)
}

func TestLicenseDelivery(t *testing.T) {
	mit := readText(t, filepath.Join(root, "LICENSE"))
	goNotice := readText(t, filepath.Join(runtime.GOROOT(), "LICENSE"))
	if fmt.Sprintf("%x", sha256.Sum256([]byte(mit))) != "5258a7fc8297d6e728c4649e8e20679ceea811326633a03c8b098a25e8459d4e" {
		t.Fatal("review changes to the approved CLI license and attribution")
	}
	if readText(t, filepath.Join(root, "internal/cli/NOTICE.txt")) != goNotice {
		t.Fatal("Go notice differs from pinned toolchain")
	}
	for _, script := range []string{"install.sh", "install.ps1"} {
		var footer strings.Builder
		for _, line := range strings.Split(strings.TrimSuffix(mit, "\n"), "\n") {
			footer.WriteString(strings.TrimSuffix("# "+line, " ") + "\n")
		}
		if !strings.HasSuffix(readText(t, filepath.Join(root, script)), footer.String()) {
			t.Fatalf("%s lacks the complete MIT text", script)
		}
	}
	out, err := exec.Command(binary, "--help").Output()
	if err != nil || !strings.Contains(string(out), mit) || !strings.Contains(string(out), goNotice) {
		t.Fatalf("missing license in plain help: %v", err)
	}
	out, err = exec.Command(binary, "help", "--json").Output()
	var result struct{ Message, RuntimeNotice string }
	if err != nil || json.Unmarshal(out, &result) != nil ||
		!strings.Contains(result.Message, mit) || result.RuntimeNotice != goNotice {
		t.Fatalf("missing or mixed license in JSON help: %v", err)
	}
}

func TestStandaloneWithoutRuntime(t *testing.T) {
	// Copy only the binary into a new directory, and give it an empty PATH/home.
	dir := t.TempDir()
	copy := filepath.Join(dir, filepath.Base(binary))
	data, err := os.ReadFile(binary)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(copy, data, 0755); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(copy, "--version", "--json")
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + filepath.Join(dir, "empty"), "HOME=" + dir, "USERPROFILE=" + dir, "NODE_OPTIONS=--require=secret-sentinel"}
	if runtime.GOOS == "windows" {
		cmd.Env = append(cmd.Env, "SystemRoot="+os.Getenv("SystemRoot"))
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("standalone: %s %v", out, err)
	}
	var r struct {
		OK      bool
		Version string
	}
	if err = json.Unmarshal(out, &r); err != nil || !r.OK || r.Version != "0.3.0" {
		t.Fatalf("invalid standalone output: %s", out)
	}
	if strings.Contains(string(out), "secret-sentinel") {
		t.Fatal("environment secret leaked")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatal("CLI unexpectedly wrote files")
	}
}

func TestStandaloneExitCodes(t *testing.T) {
	// Keep exit-code smoke tests independent of network conditions.
	// Install requests may audit the public release before selecting an error;
	// rollback is deterministically unsupported without a remote lookup.
	for _, tc := range []struct {
		args []string
		exit int
	}{{[]string{"--help"}, 0}, {[]string{"help"}, 0}, {[]string{"--json", "unknown"}, 2}, {[]string{"--json", "rollback", "personal"}, 3}} {
		cmd := exec.Command(binary, tc.args...)
		out, err := cmd.CombinedOutput()
		code := 0
		if err != nil {
			if e, ok := err.(*exec.ExitError); ok {
				code = e.ExitCode()
			} else {
				t.Fatal(err)
			}
		}
		if code != tc.exit || len(out) == 0 {
			t.Fatalf("args %v exit %d output %s", tc.args, code, out)
		}
	}
}
