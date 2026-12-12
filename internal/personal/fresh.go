package personal

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
)

const isolatedVersion = "1.1.0-rc.7.1"
const isolatedLeaf = ".siaas-personal-" + isolatedVersion

func ReleaseRoot(channel, version string) (string, error) {
	// Uninstall has no version selector. It must not fall through to a
	// different candidate or report success for a missing legacy installation.
	if channel == "candidate" && version == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if _, err := os.Lstat(filepath.Join(home, isolatedLeaf)); !os.IsNotExist(err) {
			return "", fmt.Errorf("ambiguous candidate uninstall; preserve both installations for manual recovery")
		}
	}
	if version != isolatedVersion {
		return ManagedRoot(channel)
	}
	u, err := user.Current()
	if err != nil || channel != "candidate" || os.Getenv("HOME") != u.HomeDir || os.Getenv("SIAAS_INSTALL_DIR") != "" || os.Getenv("SIAAS_DATA_DIR") != "" {
		return "", fmt.Errorf("RC7.1 requires the original user home without overrides")
	}
	return filepath.Join(u.HomeDir, isolatedLeaf), nil
}

func freshTarget(command string, r *Report, root string) error {
	expected, err := ReleaseRoot(r.Channel, r.Version)
	spec := r.runtimeSpec
	digest := sha256.Sum256(r.source)
	if command != "install" || err != nil || expected != root || spec.Version != isolatedVersion ||
		!r.SourceVerified || spec.Runtime.Version != "24.22.0" || spec.Platform != "linux" || spec.Arch != "x64" ||
		spec.SHA256 != hex.EncodeToString(digest[:]) || spec.Size != int64(len(r.source)) ||
		spec.Runtime.Name != "node-v24.22.0-linux-x64.tar.gz" || spec.Runtime.URL != "https://nodejs.org/dist/v24.22.0/node-v24.22.0-linux-x64.tar.gz" ||
		!hashRE.MatchString(spec.Runtime.SHA256) {
		return fmt.Errorf("fresh RC7.1 only; reviewed migration compatibility is required")
	}
	if _, err := os.Lstat(root); !os.IsNotExist(err) {
		return fmt.Errorf("existing installation or interrupted attempt; recovery required")
	}
	return nil
}

func verifyFresh(root string, data []byte) error {
	var item struct {
		Profile string
		Attempt string
		Binding struct{ ID, Root, Version string }
	}
	if json.Unmarshal(data, &item) != nil || item.Profile != filepath.Join(root, "profile") || item.Binding.Root != root ||
		item.Binding.Version != isolatedVersion || len(item.Binding.ID) != 36 || !hashRE.MatchString(item.Attempt) || privatePath(item.Profile) != nil {
		return fmt.Errorf("invalid fresh profile binding")
	}
	var owner struct{ ID, Root, Version, Digest string }
	marker := filepath.Join(item.Profile, ".rc71-owner.json")
	info, err := os.Lstat(marker)
	raw, readErr := os.ReadFile(marker)
	digest := sha256.Sum256(data)
	if err != nil || !info.Mode().IsRegular() || readErr != nil || json.Unmarshal(raw, &owner) != nil ||
		owner.Root != root || owner.ID != item.Binding.ID || owner.Version != isolatedVersion || owner.Digest != hex.EncodeToString(digest[:]) {
		return fmt.Errorf("missing verified profile owner")
	}
	return nil
}
