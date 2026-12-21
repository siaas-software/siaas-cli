package personal

import (
	"os"
	"os/exec"
	"os/user"
	"strings"
	"syscall"
	"unsafe"
)

func originalHome(u *user.User) bool {
	return strings.EqualFold(os.Getenv("USERPROFILE"), u.HomeDir) && !strings.HasPrefix(u.HomeDir, `\\`)
}
func ownedPath(path string, info os.FileInfo) bool {
	// Require the directory or file owner to match the effective account.
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	if !ok || data.FileAttributes&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return false
	}
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return false
	}
	var owner *syscall.SID
	var descriptor syscall.Handle
	result, _, _ := syscall.NewLazyDLL("advapi32.dll").NewProc("GetNamedSecurityInfoW").Call(uintptr(unsafe.Pointer(p)), 1, 1, uintptr(unsafe.Pointer(&owner)), 0, 0, 0, uintptr(unsafe.Pointer(&descriptor)))
	if result != 0 || descriptor == 0 {
		return false
	}
	defer syscall.LocalFree(descriptor)
	if owner == nil {
		return false
	}
	sid, err := owner.String()
	u, e := user.Current()
	return e == nil && err == nil && sid == u.Uid
}
func detach(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP | 0x08000000}
}
