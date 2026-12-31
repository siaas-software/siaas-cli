package personal

import (
	"bufio"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Protocol 1. Inner executable digests from the verified 24.24.0 archives
// pinned in fresh.go. Never search PATH, a shared root or an older profile.
const linuxBinary = "33a44002e9325102d5c6b62ded489d780fa5de598991538bc3c83187718ce48f"
const windowsBinary = "48d1892809ac34d21aed7b21b3fbf6d6a4273b34a6637215e02f2d8fcefcb38e"

var invalidInstall = errors.New("invalid installed runtime")

type installedRuntime struct{ node, entry, dir, root, id, version string }
type HeadlessStatus struct {
	Protocol int    `json:"protocol"`
	Version  string `json:"version"`
	State    string `json:"state"`
	Instance string `json:"instance"`
}

func protectedFile(home, path string, limit int64) (*os.File, error) {
	if !strings.HasPrefix(path, home+string(os.PathSeparator)) || privatePath(filepath.Dir(path)) != nil {
		return nil, invalidInstall
	}
	for p := filepath.Dir(path); ; p = filepath.Dir(p) {
		info, e := os.Lstat(p)
		if e != nil || !info.IsDir() || !ownedPath(p, info) {
			return nil, invalidInstall
		}
		if p == home {
			break
		}
		if p == filepath.Dir(p) {
			return nil, invalidInstall
		}
	}
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() <= 0 || info.Size() > limit || !ownedPath(path, info) {
		return nil, invalidInstall
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, invalidInstall
	}
	opened, e := f.Stat()
	if e != nil || !os.SameFile(info, opened) {
		f.Close()
		return nil, invalidInstall
	}
	return f, nil
}

func checkedDigest(home, path string, limit int64, expected string) bool {
	f, err := protectedFile(home, path, limit)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, io.LimitReader(f, limit+1))
	return err == nil && n > 0 && n <= limit && hex.EncodeToString(h.Sum(nil)) == expected
}
func metadata(home, path string, limit int64) []byte {
	f, e := protectedFile(home, path, limit)
	if e != nil {
		return nil
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil || (runtime.GOOS == "linux" && info.Mode().Perm()&0077 != 0) {
		return nil
	}
	raw, e := io.ReadAll(io.LimitReader(f, limit+1))
	if e != nil || int64(len(raw)) > limit {
		return nil
	}
	return raw
}

// The direct installer retains an empty SQLite mutex after activation.
// Authenticate the completed journal. The helper probes the actual lock.
func journalOK(home, root, id, digest, version string) bool {
	key := metadata(home, filepath.Join(root, ".install-key"), 32)
	var journal struct {
		Data json.RawMessage
		Mac  string
	}
	if len(key) != 32 || json.Unmarshal(metadata(home, filepath.Join(root, ".install.json"), 65536), &journal) != nil {
		return false
	}
	h := hmac.New(sha256.New, key)
	h.Write(journal.Data)
	mac, err := hex.DecodeString(journal.Mac)
	if err != nil || !hmac.Equal(mac, h.Sum(nil)) {
		return false
	}
	var state struct {
		Schema         int
		Phase, Receipt string
		Proof          struct{ Root, ID, Version string }
	}
	return json.Unmarshal(journal.Data, &state) == nil && state.Schema == 1 && state.Phase == "done" && state.Receipt == digest && state.Proof.ID == id && state.Proof.Root == root && state.Proof.Version == version
}
func installed(home string) (*installedRuntime, error) {
	return installedInstance(home, "primary")
}

func instanceRoot(home, instance, version string) (string, error) {
	if !linuxOnlyRelease(version) {
		return "", invalidInstall
	}
	leaf := ".siaas-personal-" + version
	switch instance {
	case "primary":
	case "secondary":
		leaf += "-secondary"
	default:
		return "", invalidInstall
	}
	return filepath.Join(home, leaf), nil
}

// An unversioned lifecycle command must never pick a winner between
// installations. Even a dangling link or a partial root makes the slot busy.
func slotVersion(home, instance string) (string, error) {
	var selected string
	for _, version := range []string{rc91Version, rc95Version} {
		root, err := instanceRoot(home, instance, version)
		if err != nil {
			return "", err
		}
		info, err := os.Lstat(root)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.IsDir() || selected != "" || version == rc95Version && runtime.GOOS != "linux" {
			return "", invalidInstall
		}
		selected = version
	}
	if selected == "" {
		return "", invalidInstall
	}
	return selected, nil
}

func installedInstance(home, instance string) (*installedRuntime, error) {
	version, err := slotVersion(home, instance)
	if err != nil {
		return nil, err
	}
	root, err := instanceRoot(home, instance, version)
	if err != nil {
		return nil, err
	}
	for _, name := range []string{".operation-lock", ".cli-lock"} {
		if _, err := os.Lstat(filepath.Join(root, name)); !os.IsNotExist(err) {
			return nil, invalidInstall
		}
	}
	data := metadata(home, filepath.Join(root, "current.json"), 65536)
	var item struct {
		Version, Tag, Folder, Profile string
		Previous                      any
		CLIManaged, InstanceProtocol  int
		Attempt                       string
		Binding                       struct{ Root, Version, ID, Instance string }
		Runtime                       struct{ Node, Version, BinarySha256 string }
		Headless                      struct {
			Version           int
			Directory, Sha256 string
		}
	}
	if json.Unmarshal(data, &item) != nil || item.Version != version || item.Tag != "v"+version || item.Previous != nil ||
		item.Profile != filepath.Join(root, "profile") || item.Binding.Instance != instance || item.Binding.Root != root || item.Binding.Version != version ||
		!regexp.MustCompile("^[a-f0-9-]{36}$").MatchString(item.Binding.ID) ||
		!regexp.MustCompile(`^`+regexp.QuoteMeta(version)+`-[0-9]+$`).MatchString(item.Folder) || item.Headless.Version != 1 {
		return nil, invalidInstall
	}
	raw := metadata(home, filepath.Join(item.Profile, ".rc71-owner.json"), 65536)
	var owner struct{ Root, Version, ID, Digest, Instance string }
	digest := sha256.Sum256(data)
	if json.Unmarshal(raw, &owner) != nil || owner.Instance != instance || owner.ID != item.Binding.ID || owner.Version != version || owner.Root != root || owner.Digest != hex.EncodeToString(digest[:]) {
		return nil, invalidInstall
	}
	if item.CLIManaged == 0 {
		if !journalOK(home, root, owner.ID, owner.Digest, version) {
			return nil, invalidInstall
		}
	} else {
		if runtime.GOOS != "linux" || item.CLIManaged != 1 || item.InstanceProtocol != 1 || !hashRE.MatchString(item.Attempt) || verifyFresh(root, data, version) != nil {
			return nil, invalidInstall
		}
		var cli struct {
			ownership
			Attempt string
		}
		if json.Unmarshal(metadata(home, filepath.Join(root, "cli-owner.json"), 65536), &cli) != nil || cli.Schema != 1 || cli.Root != root || cli.Channel != "candidate" || cli.Protocol != "siaas.personal.first-party-m2" || cli.Attempt != item.Attempt {
			return nil, invalidInstall
		}
	}
	platform, bin, pin := "linux", "bin/node", linuxBinary
	if runtime.GOOS == "windows" {
		platform, bin, pin = "win32", "node.exe", windowsBinary
	}
	node := filepath.Join(root, "runtimes", "node-v"+isolatedNode+"-"+platform+"-x64", bin)
	dir := filepath.Join(root, "versions", item.Folder)
	folder := item.Headless.Directory
	if folder != "linux-unpacked" && platform == "linux" || folder != "win-unpacked" && platform == "win32" {
		return nil, invalidInstall
	}
	entry := filepath.Join(dir, "dist", folder, "resources", "server", "headless.cjs")
	if item.Runtime.Node != node || item.Runtime.Version != isolatedNode || item.Runtime.BinarySha256 != pin ||
		!checkedDigest(home, node, 200<<20, pin) || !checkedDigest(home, entry, 16<<20, item.Headless.Sha256) {
		return nil, invalidInstall
	}
	return &installedRuntime{node, entry, dir, root, item.Binding.ID, version}, nil
}

// Kill only a child we created before handoff. Never signal a recorded PID.
func (v *installedRuntime) invoke(verb string) string {
	cmd := exec.Command(v.node, "--no-addons", "--no-global-search-paths", v.entry, verb)
	cmd.Dir = v.dir
	cmd.Env = []string{"SIAAS_INSTALL_DIR=" + v.root, "SIAAS_DATA_DIR=" + filepath.Join(v.root, "profile"), "SIAAS_INSTALLATION_ID=" + v.id, "NODE_ENV=production"}
	detach(cmd)
	input, err := cmd.StdinPipe()
	if err != nil {
		return "unavailable"
	}
	defer input.Close()
	output, err := cmd.StdoutPipe()
	if err != nil {
		return "unavailable"
	}
	defer output.Close()
	if cmd.Start() != nil {
		return "unavailable"
	}
	state := make(chan string, 1)
	go func() {
		reader := bufio.NewReader(io.LimitReader(output, 64))
		line, e := reader.ReadString('\n')
		if verb == "start" && e == nil && line == "ready\n" {
			if _, e = input.Write([]byte("1")); e == nil {
				line, e = reader.ReadString('\n')
			}
		} else if line == "running\n" && verb == "start" {
			e = invalidInstall
		}
		if e != nil {
			line = ""
		}
		state <- line
	}()
	select {
	case line := <-state:
		switch line {
		case "running\n", "stopped\n", "disabled\n":
			if verb == "start" && line == "running\n" {
				cmd.Process.Release()
				return "running"
			}
			done := make(chan error, 1)
			go func() { done <- cmd.Wait() }()
			select {
			case e := <-done:
				if e == nil {
					return strings.TrimSpace(line)
				}
			case <-time.After(2 * time.Second):
				cmd.Process.Kill()
				<-done
			}
			return "unavailable"
		}
	case <-time.After(12 * time.Second):
	}
	cmd.Process.Kill()
	cmd.Wait()
	return "unavailable"
}

func Headless(verb string) (*HeadlessStatus, int) {
	return HeadlessInstance(verb, "primary")
}
func HeadlessInstance(verb, instance string) (*HeadlessStatus, int) {
	status := &HeadlessStatus{Protocol: 1, Version: "", State: "unavailable"}
	if _, err := instanceRoot("", instance, rc95Version); err != nil {
		return status, 2
	}
	status.Instance = instance
	if runtime.GOARCH != "amd64" || (runtime.GOOS != "linux" && runtime.GOOS != "windows") {
		return status, 3
	}
	u, e := user.Current()
	if e != nil || !originalHome(u) || os.Getenv("SIAAS_INSTALL_DIR") != "" || os.Getenv("SIAAS_DATA_DIR") != "" || os.Getenv("SIAAS_INSTALLATION_ID") != "" {
		return status, 4
	}
	v, e := installedInstance(u.HomeDir, instance)
	if e != nil {
		return status, 4
	}
	status.Version = v.version
	status.State = v.invoke(verb)
	if status.State == "unavailable" || verb == "stop" && status.State == "running" || (verb == "start" || verb == "restart") && status.State != "running" {
		return status, 5
	}
	return status, 0
}
