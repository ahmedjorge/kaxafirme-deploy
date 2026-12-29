//go:build windows

package native

import (
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

func privileged() bool {
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("IsUserAnAdmin").Call()
	return r != 0
}

// adminOnly: the folders that Windows lets only administrators change.
func adminOnly(path string) bool {
	p := strings.ToLower(filepath.Clean(path))
	for _, name := range []string{"ProgramFiles", "ProgramW6432", "ProgramFiles(x86)", "SystemRoot"} {
		if base := os.Getenv(name); base != "" && strings.HasPrefix(p, strings.ToLower(filepath.Clean(base))+`\`) {
			info, e := os.Lstat(path)
			return os.IsNotExist(e) || e == nil && info.Mode()&os.ModeSymlink == 0
		}
	}
	return false
}

// addToPath appends dir to the PATH of the machine or of the user, keeping the %variables% the
// registry value holds, and tells the open programs that it changed.
func addToPath(dir string, machine bool) error {
	key := `[Microsoft.Win32.Registry]::CurrentUser.OpenSubKey('Environment',$true)`
	if machine {
		key = `[Microsoft.Win32.Registry]::LocalMachine.OpenSubKey('SYSTEM\CurrentControlSet\Control\Session Manager\Environment',$true)`
	}
	return powershell("$ErrorActionPreference='Stop';$k=" + key + ";$p=[string]$k.GetValue('Path','',[Microsoft.Win32.RegistryValueOptions]::DoNotExpandEnvironmentNames);$d=" + ps(dir) +
		";if(-not (($p -split ';') -contains $d)){$k.SetValue('Path',($(if($p){$p.TrimEnd(';')+';'}else{''})+$d),[Microsoft.Win32.RegistryValueKind]::ExpandString);[Environment]::SetEnvironmentVariable('KXF_PATH_CHANGED','1','User');[Environment]::SetEnvironmentVariable('KXF_PATH_CHANGED',$null,'User')}")
}
