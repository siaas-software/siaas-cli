package personal

import (
	"os"
	"os/exec"
	"os/user"
	"syscall"
)

func originalHome(u *user.User) bool {
	return os.Getuid() != 0 && os.Getenv("HOME") == u.HomeDir && verifyAccountHome(u) == nil
}
func ownedPath(_ string, info os.FileInfo) bool {
	s, ok := info.Sys().(*syscall.Stat_t)
	return ok && s.Uid == uint32(os.Getuid()) && info.Mode().Perm()&0022 == 0 && (info.IsDir() || s.Nlink == 1)
}
func detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
