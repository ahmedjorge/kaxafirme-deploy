//go:build windows

package updaterkit

import (
	"encoding/base64"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"

	"golang.org/x/sys/windows"
)

// WindowsSystem is the updater on Windows. The service (LocalSystem) finds the installations
// of every user and replaces binaries; the session agent (started at login) asks the user and
// restarts applications, since a service cannot show windows on the user's desktop.
type WindowsSystem struct{}

func (WindowsSystem) Receipts() []Receipt {
	users := filepath.Join(os.Getenv("SystemDrive")+`\`, "Users")
	if local := os.Getenv("LOCALAPPDATA"); local != "" && !strings.Contains(strings.ToLower(local), `\systemprofile\`) {
		// Session agent: only the user's own installations.
		return readReceipts(filepath.Join(local, "Programs", "kxf-*", "kxf-install.json"))
	}
	return readReceipts(filepath.Join(users, "*", "AppData", "Local", "Programs", "kxf-*", "kxf-install.json"))
}

func (WindowsSystem) Platform() string { return "windows-" + runtime.GOARCH }

func hidden(name string, args ...string) *exec.Cmd {
	cmd := exec.Command(name, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return cmd
}

func powershell(script string) ([]byte, error) {
	u := utf16.Encode([]rune(script))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		b[i*2], b[i*2+1] = byte(v), byte(v>>8)
	}
	return hidden("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(b)).Output()
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }

func (WindowsSystem) StopService(name string) error {
	_, err := powershell("$s=Get-Service -Name " + quote(name) + " -ErrorAction SilentlyContinue;if($s -and $s.Status -ne 'Stopped'){$s.Stop();$s.WaitForStatus('Stopped',[TimeSpan]::FromSeconds(30))}")
	return err
}

func (WindowsSystem) StartService(name string) error { return hidden("sc.exe", "start", name).Run() }

func (WindowsSystem) Running(binary string) bool {
	out, _ := powershell("@(Get-Process | Where-Object { $_.Path -eq " + quote(binary) + " -or $_.Path -eq " + quote(binary+".old") + " }).Count")
	return strings.TrimSpace(string(out)) != "0" && strings.TrimSpace(string(out)) != ""
}

func (WindowsSystem) Restart(binary string) error {
	_, _ = powershell("Get-Process | Where-Object { $_.Path -eq " + quote(binary) + " -or $_.Path -eq " + quote(binary+".old") + " } | Stop-Process -Force")
	cmd := exec.Command(binary)
	cmd.Dir = filepath.Dir(binary)
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x00000008}
	return cmd.Start()
}

var user32 = syscall.NewLazyDLL("user32.dll")

func (WindowsSystem) Ask(title, text string) (bool, bool) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	const yesNo, question, topmost, idYes = 0x4, 0x20, 0x40000, 6
	r, _, _ := user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), yesNo|question|topmost)
	if r == 0 {
		return false, false
	}
	return r == idYes, true
}

func (WindowsSystem) Notify(title, text string) {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	const info, topmost = 0x40, 0x40000
	go user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), info|topmost)
}

// ServiceRunning reads the service state with query rights only (no administrator needed).
func (WindowsSystem) ServiceRunning(name string) bool {
	m, err := windows.OpenSCManager(nil, nil, windows.SC_MANAGER_CONNECT)
	if err != nil {
		return false
	}
	defer windows.CloseServiceHandle(m)
	n, err := windows.UTF16PtrFromString(name)
	if err != nil {
		return false
	}
	h, err := windows.OpenService(m, n, windows.SERVICE_QUERY_STATUS)
	if err != nil {
		return false
	}
	defer windows.CloseServiceHandle(h)
	var st windows.SERVICE_STATUS
	if windows.QueryServiceStatus(h, &st) != nil {
		return false
	}
	return st.CurrentState == windows.SERVICE_RUNNING
}
