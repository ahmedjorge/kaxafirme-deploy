//go:build windows

package updaterkit

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}

func updaterBinary() string {
	return filepath.Join(os.Getenv("ProgramFiles"), "KXF", "kxf-updater", "kxf-updater.exe")
}

// removalStep runs the internal steps of the removal on Windows:
//   - started from the installed program, a copy in %TEMP% continues (a running .exe cannot
//     be deleted) and this process ends;
//   - --kxf-elevated: the administrator part (the service and the Program Files folder).
func removalStep(args []string) (bool, int) {
	if os.Getenv("KXF_LANG") == "" {
		_ = os.Setenv("KXF_LANG", uiLanguage(windowsLanguage()))
	}
	has := func(flag string) bool {
		for _, a := range args {
			if a == flag {
				return true
			}
		}
		return false
	}
	if has("--kxf-elevated") {
		if err := removeMachinePart(has("--kxf-purge")); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return true, 1
		}
		return true, 0
	}
	self, err := os.Executable()
	if err != nil || has("--kxf-copy") || !strings.EqualFold(filepath.Dir(self), filepath.Dir(updaterBinary())) {
		return false, 0
	}
	b, err := os.ReadFile(self)
	if err != nil {
		return false, 0
	}
	copyPath := filepath.Join(os.TempDir(), fmt.Sprintf("kxf-updater-remove-%d.exe", os.Getpid()))
	if os.WriteFile(copyPath, b, 0o755) != nil {
		return false, 0
	}
	if startDetached(copyPath, append(append([]string{"uninstall-updater"}, args...), "--kxf-copy")) != nil {
		return false, 0
	}
	return true, 0
}

const (
	mbYesNoCancel = 0x3
	mbQuestion    = 0x20
	mbInfo        = 0x40
	mbError       = 0x10
	mbTopmost     = 0x40000
	idYes, idNo   = 6, 7
)

func messageBox(title, text string, flags uintptr) uintptr {
	t, _ := syscall.UTF16PtrFromString(title)
	m, _ := syscall.UTF16PtrFromString(text)
	r, _, _ := user32.NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(m)), uintptr(unsafe.Pointer(t)), flags)
	return r
}

// chooseRemoval without the window (the window has its own choice, ui --remove).
func chooseRemoval(apps []string) (bool, error) {
	q := text("remove-question") + "\n\n"
	if len(apps) > 0 {
		q += text("remove-installed") + "\n  • " + strings.Join(apps, "\n  • ") + "\n\n"
	}
	yes, no := "Sim", "Não"
	if strings.HasPrefix(uiLanguage(windowsLanguage()), "en") {
		yes, no = "Yes", "No"
	}
	q += yes + ": " + text("remove-updater") + "\n" + no + ": " + text("remove-apps")
	switch messageBox(text("remove-title"), q, mbYesNoCancel|mbQuestion|mbTopmost) {
	case idYes:
		return false, nil
	case idNo:
		return true, nil
	}
	return false, errCancelled
}

func confirmRemoval(apps bool) bool {
	q := text("remove-confirm-updater")
	if apps {
		q = text("remove-confirm-all")
	}
	ok, _ := WindowsSystem{}.Ask(text("remove-title"), q)
	return ok
}

func finishRemoval(apps bool, err error) {
	msg, flags := text("removed-updater"), uintptr(mbInfo|mbTopmost)
	if apps {
		msg = text("removed-all")
	}
	if err != nil {
		msg, flags = text("remove-failed")+"\n"+err.Error(), mbError|mbTopmost
	}
	messageBox(text("remove-title"), msg, flags)
	// The copy in %TEMP% that ran the removal deletes itself once it ends.
	if self, e := os.Executable(); e == nil && strings.HasPrefix(filepath.Base(self), "kxf-updater-remove-") {
		cmd := exec.Command("cmd.exe", "/c", "ping -n 3 127.0.0.1 >nul & del /f /q \""+self+"\"")
		hideWindow(cmd)
		_ = cmd.Start()
	}
}

func isAdmin() bool { return windows.GetCurrentProcessToken().IsElevated() }

// removeUpdater: the user's part here (login agent, menu, Apps & features entry, kxf CLI,
// launcher), the machine's part (service, Program Files) as administrator.
func removeUpdater(keepLauncher, purge bool) error {
	args := []string{"uninstall-updater", "--kxf-elevated"}
	if purge {
		args = append(args, "--kxf-purge")
	}
	var err error
	if isAdmin() {
		err = removeMachinePart(purge)
	} else if self, e := os.Executable(); e != nil {
		err = e
	} else {
		quoted := make([]string, len(args))
		for i, a := range args {
			quoted[i] = quote(a)
		}
		// UAC prompt; -Wait so the result is known. Refused: the error says so.
		_, err = powershell("$p=Start-Process -FilePath " + quote(self) + " -ArgumentList " + strings.Join(quoted, ",") + " -Verb RunAs -Wait -PassThru; exit $p.ExitCode")
		if err != nil {
			err = fmt.Errorf("administrator rights are needed to remove the KXF Updater service (%v)", err)
		}
	}
	// The user's part also when the service could not be removed: nothing points at it any more.
	_ = hidden("reg.exe", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "KXF Updater", "/f").Run()
	_ = hidden("reg.exe", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\kxf-updater`, "/f").Run()
	programs := filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs")
	for _, f := range []string{"KXF Updater.lnk", "Desinstalar KXF Updater.lnk", "Uninstall KXF Updater.lnk"} {
		_ = os.Remove(filepath.Join(programs, f))
	}
	local := os.Getenv("LOCALAPPDATA")
	bin := filepath.Join(local, "Programs", "KXF", "bin")
	for _, name := range []string{"kxf.exe", "kaxf.exe"} {
		if p := filepath.Join(bin, name); isRuntimeCopy(p) {
			_ = os.Remove(p)
		}
	}
	if entries, e := os.ReadDir(bin); e == nil && len(entries) == 0 {
		_ = os.Remove(bin)
		_, _ = powershell("$p=[Environment]::GetEnvironmentVariable('Path','User');$d=" + quote(bin) + ";[Environment]::SetEnvironmentVariable('Path',((($p -split ';') | Where-Object { $_ -and $_ -ne $d }) -join ';'),'User')")
	}
	if !keepLauncher {
		_ = os.Remove(filepath.Join(local, "Programs", "KXF", "kxf-launcher.exe"))
		_ = os.Remove(filepath.Join(local, "Programs", "KXF", "kxf-launcher.exe.old"))
		_ = os.Remove(filepath.Join(local, "Programs", "KXF"))
	}
	if purge {
		_ = os.RemoveAll(filepath.Join(local, "KXF"))
	}
	return err
}

// removeMachinePart (administrator): stops and deletes the service, ends the other KXF Updater
// processes (login agents, windows) and deletes the program folder.
func removeMachinePart(purge bool) error {
	_ = hidden("sc.exe", "stop", "kxf-updater").Run()
	if err := removeService(); err != nil {
		return err
	}
	_ = hidden("taskkill.exe", "/F", "/IM", "kxf-updater.exe").Run()
	dir := filepath.Dir(updaterBinary())
	if err := os.RemoveAll(dir); err != nil && !os.IsNotExist(err) {
		return err
	}
	_ = os.Remove(filepath.Dir(dir)) // %ProgramFiles%\KXF when empty
	// The machine's Apps & features entry (native.updaterUninstallKey).
	_ = hidden("reg.exe", "delete", `HKLM\Software\Microsoft\Windows\CurrentVersion\Uninstall\kxf-updater`, "/f").Run()
	if purge {
		_ = os.RemoveAll(filepath.Join(os.Getenv("ProgramData"), "KXF", "updates"))
		_ = os.Remove(filepath.Join(os.Getenv("ProgramData"), "KXF"))
	}
	return nil
}

func removeService() error {
	out, err := hidden("sc.exe", "delete", "kxf-updater").CombinedOutput()
	if err != nil && !strings.Contains(string(out), "1060") { // 1060: the service does not exist
		return fmt.Errorf("sc delete kxf-updater: %s", strings.TrimSpace(string(out)))
	}
	return nil
}

// removeView opens the KXF Updater window with the «Uninstall KXF Updater» choice.
func removeView() int {
	openRemove = true
	return ui(false)
}
