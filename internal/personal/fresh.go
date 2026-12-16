package personal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const isolatedVersion = "1.1.0-rc.7.1"
const rc72Version = "1.1.0-rc.7.2"
const rc721Version = "1.1.0-rc.7.2.1"

func isolatedRelease(version string) bool {
	return version == isolatedVersion || version == rc72Version || version == rc721Version
}

const isolatedNode = "24.24.0"
const isolatedArchive = "node-v" + isolatedNode + "-linux-x64.tar.gz"
const isolatedSHA256 = "dde10a3a9dc4b3a942ecd0aef322dd9ed3ad869eebe7988cfba8101efd6ea937"

// Read-only manifest verification. Windows has no CLI lifecycle adapter.
const isolatedWindowsSHA256 = "97cde0e6f2bfc44422cdb37ea507ca06f257b8bd70852ee532d44684e46561fc"
const isolatedLeaf = ".siaas-personal-" + isolatedVersion

// The shipped Linux binary uses CGO_ENABLED=0. If the UID is missing,
// os/user.Current (and its LookupId cache) can fall back to USER and HOME.
// Require one matching local account record before routing a removal.
func accountMatches(u *user.User, records []byte) bool {
	matched := false
	for _, line := range strings.Split(string(records), "\n") {
		fields := strings.SplitN(strings.TrimSpace(line), ":", 7)
		if len(fields) < 3 || strings.HasPrefix(fields[0], "#") || fields[2] != u.Uid {
			continue
		}
		if matched || len(fields) != 7 || fields[0] != u.Username || fields[3] != u.Gid || fields[5] != u.HomeDir {
			return false
		}
		matched = true
	}
	return matched
}

func candidateRemovalRoot() (string, error) {
	// Candidate removal is only available to the existing Linux x64 adapter.
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		return "", fail("unsupported_platform")
	}
	u, err := user.Current()
	if err != nil || os.Getuid() != os.Geteuid() || u.Uid != strconv.Itoa(os.Getuid()) ||
		u.HomeDir == "" || u.HomeDir == "/" || os.Getenv("HOME") != u.HomeDir ||
		os.Getenv("SIAAS_INSTALL_DIR") != "" || os.Getenv("SIAAS_DATA_DIR") != "" {
		return "", fmt.Errorf("unverified account home for candidate uninstall")
	}
	records, err := os.ReadFile("/etc/passwd")
	if err != nil || !accountMatches(u, records) {
		return "", fmt.Errorf("ambiguous candidate account")
	}
	info, err := os.Lstat(u.HomeDir)
	if err != nil || !info.IsDir() || privatePath(u.HomeDir) != nil {
		return "", fmt.Errorf("unsafe account home")
	}
	// Uninstall has no version selector. Partial roots and dangling links count.
	for _, leaf := range []string{isolatedLeaf, ".siaas-personal-" + rc72Version, ".siaas-personal-" + rc721Version} {
		if _, err := os.Lstat(filepath.Join(u.HomeDir, leaf)); !os.IsNotExist(err) {
			return "", fmt.Errorf("ambiguous candidate uninstall; preserve all installations for manual recovery")
		}
	}
	root := channelRoot(u.HomeDir, "candidate")
	if err := privatePath(root); err != nil {
		return "", err
	}
	return root, nil
}

func ReleaseRoot(channel, version string) (string, error) {
	if channel == "candidate" && version == "" {
		return candidateRemovalRoot()
	}
	if !isolatedRelease(version) {
		return ManagedRoot(channel)
	}
	u, err := user.Current()
	if err != nil || channel != "candidate" || os.Getenv("HOME") != u.HomeDir || os.Getenv("SIAAS_INSTALL_DIR") != "" || os.Getenv("SIAAS_DATA_DIR") != "" {
		return "", fmt.Errorf("RC7.1/RC7.2/RC7.2.1 requires the original user home without overrides")
	}
	return filepath.Join(u.HomeDir, ".siaas-personal-"+version), nil
}

// Read the fixed OS identity without executing or sourcing it.
func ubuntu2204(text string) bool {
	values := map[string][]string{"ID": nil, "VERSION_ID": nil}
	for _, line := range strings.Split(text, "\n") {
		key, value, ok := strings.Cut(line, "=")
		if _, wanted := values[key]; ok && wanted {
			values[key] = append(values[key], value)
		}
	}
	id, version := values["ID"], values["VERSION_ID"]
	return len(id) == 1 && len(version) == 1 &&
		(id[0] == "ubuntu" || id[0] == "\"ubuntu\"") &&
		(version[0] == "22.04" || version[0] == "\"22.04\"")
}

func requireRC71LinuxDesktop() error {
	raw, err := os.ReadFile("/etc/os-release")
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" || err != nil || !ubuntu2204(string(raw)) {
		return fmt.Errorf("RC7.1/RC7.2/RC7.2.1 Linux desktop requires Ubuntu 22.04 x64 with a working Chromium sandbox")
	}
	return nil
}

func freshTarget(command string, r *Report, root string) error {
	if err := requireRC71LinuxDesktop(); err != nil {
		return err
	}
	expected, err := ReleaseRoot(r.Channel, r.Version)
	spec := r.runtimeSpec
	digest := sha256.Sum256(r.source)
	if command != "install" || err != nil || expected != root || !isolatedRelease(r.Version) || spec.Version != r.Version ||
		!r.SourceVerified || spec.Runtime.Version != isolatedNode || spec.Platform != "linux" || spec.Arch != "x64" ||
		spec.SHA256 != hex.EncodeToString(digest[:]) || spec.Size != int64(len(r.source)) ||
		spec.Runtime.Name != isolatedArchive || spec.Runtime.URL != "https://nodejs.org/dist/v"+isolatedNode+"/"+isolatedArchive ||
		spec.Runtime.SHA256 != isolatedSHA256 {
		return fmt.Errorf("fresh RC7.1/RC7.2/RC7.2.1 only; reviewed migration compatibility is required")
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		return fmt.Errorf("existing installation or interrupted attempt; recovery required")
	}
	return nil
}

func verifyFresh(root string, data []byte, version string) error {
	var item struct {
		Profile string
		Attempt string
		Binding struct{ ID, Root, Version string }
	}
	if json.Unmarshal(data, &item) != nil || item.Profile != filepath.Join(root, "profile") || item.Binding.Root != root ||
		!isolatedRelease(version) || filepath.Base(root) != ".siaas-personal-"+version || item.Binding.Version != version || len(item.Binding.ID) != 36 || !hashRE.MatchString(item.Attempt) || privatePath(item.Profile) != nil {
		return fmt.Errorf("invalid fresh profile binding")
	}
	var owner struct{ ID, Root, Version, Digest string }
	marker := filepath.Join(item.Profile, ".rc71-owner.json")
	info, err := os.Lstat(marker)
	raw, readErr := os.ReadFile(marker)
	digest := sha256.Sum256(data)
	if err != nil || !info.Mode().IsRegular() || readErr != nil || json.Unmarshal(raw, &owner) != nil ||
		owner.Root != root || owner.ID != item.Binding.ID || owner.Version != version || owner.Digest != hex.EncodeToString(digest[:]) {
		return fmt.Errorf("missing verified profile owner")
	}
	return nil
}
