//go:build !windows && !linux

package personal

import (
	"os"
	"os/exec"
	"os/user"
)

func originalHome(*user.User) bool       { return false }
func ownedPath(string, os.FileInfo) bool { return false }
func detach(*exec.Cmd)                   {}
