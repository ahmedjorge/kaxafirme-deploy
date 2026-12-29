// Package native manages user installations of KXF artifacts and OS launchers/services.
package native

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
	"unicode/utf16"
)

type Spec struct {
	ServiceHost                    []byte `json:"-"`
	Project, Target, Version, Mode string
	Flexible                       bool
	ServiceArgs                    []string
	// TrayArgs start the program at login while it runs as a service (its tray icon).
	TrayArgs []string `json:",omitempty"`
	// Repository (OWNER/REPO) publishes the releases with kxf-update.json; RootSHA256 pins the
	// KXF signing root that must sign it. Both are read by the KXF updater service.
	Repository string `json:",omitempty"`
	RootSHA256 string `json:",omitempty"`
	// Channel is the release holding the target's newest kxf-update.json in a shared repository; empty means the
	// repository's latest release.
	Channel string `json:",omitempty"`
	// Title is the launcher name; empty means "<project> <target>".
	Title string `json:",omitempty"`
	// Icon is a 256×256 PNG and ICNS the macOS icon; both are optional and installed with the launcher.
	Icon []byte `json:"-"`
	ICNS []byte `json:"-"`
	// LauncherProgram is the KXF Launcher installed with the application (the KXF Updater
	// program); empty in older installers.
	LauncherProgram []byte `json:"-"`
}
type Record struct {
	Spec                      Spec
	Binary, Launcher, Service string
	Icon                      string `json:",omitempty"`
	// Uninstaller is the copy of the installer kept with the installation; UninstallLauncher its
	// menu entry and UninstallKey the Windows «Apps & features» registry key.
	Uninstaller       string `json:",omitempty"`
	UninstallLauncher string `json:",omitempty"`
	UninstallKey      string `json:",omitempty"`
	// Entry is the KXF Launcher that shortcuts, services and login entries start.
	Entry string `json:",omitempty"`
	// Tray is the login entry that starts the tray client of a service (Windows Run value
	// name, or the Linux autostart file).
	Tray string `json:",omitempty"`
}

func title(s Spec) string {
	if s.Title != "" {
		return s.Title
	}
	return s.Project + " " + s.Target
}

var valid = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*$`)

func id(s Spec) string { return "kxf-" + s.Project + "-" + s.Target }
func root(s Spec) (string, error) {
	if !valid.MatchString(s.Project) || !valid.MatchString(s.Target) {
		return "", errors.New(Text("invalid installation identity"))
	}
	h, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	switch runtime.GOOS {
	case "windows":
		b := os.Getenv("LOCALAPPDATA")
		if b == "" {
			return "", errors.New(Text("LOCALAPPDATA is missing"))
		}
		return filepath.Join(b, "Programs", id(s)), nil
	case "darwin":
		return filepath.Join(h, "Applications", id(s)+".app"), nil
	default:
		return filepath.Join(h, ".local", "share", id(s)), nil
	}
}
func run(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	hide(cmd)
	b, e := cmd.CombinedOutput()
	if e != nil {
		return fmt.Errorf("%s: %w: %s", name, e, b)
	}
	return nil
}
func write(p string, b []byte, mode os.FileMode) error {
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		return e
	}
	return os.WriteFile(p, b, mode)
}
func Exists(s Spec) bool {
	p, e := root(s)
	if e != nil {
		return false
	}
	_, e = os.Stat(filepath.Join(p, "kxf-install.json"))
	return e == nil
}
func Install(s Spec, payload []byte, reinstall bool, mode string) error {
	if mode != "" {
		if !s.Flexible && mode != s.Mode {
			return fmt.Errorf(Text("installer mode is fixed: %s"), s.Mode)
		}
		s.Mode = mode
	}
	if s.Mode != "application" && s.Mode != "service" && s.Mode != "both" {
		return fmt.Errorf(Text("invalid installation mode: %s"), s.Mode)
	}
	dir, e := root(s)
	if e != nil {
		return e
	}
	if Exists(s) {
		if !reinstall {
			return errors.New(Text("already installed; use --reinstall"))
		}
		if e = Uninstall(s); e != nil {
			return e
		}
	}
	r := Record{Spec: s, Binary: filepath.Join(dir, id(s))}
	if runtime.GOOS == "windows" {
		r.Binary += ".exe"
		if s.Mode != "application" {
			systemDir, e := systemRoot(s)
			if e != nil {
				return e
			}
			r.Binary = filepath.Join(systemDir, id(s)+".exe")
		}
	}
	if runtime.GOOS == "darwin" {
		r.Binary = filepath.Join(dir, "Contents", "MacOS", id(s))
	}
	if e = write(r.Binary, payload, 0755); e != nil {
		return e
	}
	// Save the receipt before external registration so partial installs can be uninstalled.
	save := func() error {
		b, e := json.MarshalIndent(r, "", "  ")
		if e != nil {
			return e
		}
		return write(filepath.Join(dir, "kxf-install.json"), b, 0644)
	}
	if e = installLauncher(&r); e != nil {
		return e
	}
	if e = save(); e != nil {
		return e
	}
	if s.Mode != "service" {
		if e = application(&r); e != nil {
			_ = save()
			return e
		}
		if e = save(); e != nil {
			return e
		}
	}
	if s.Mode != "application" {
		if e = service(&r, save); e != nil {
			return e
		}
		if e = save(); e != nil {
			return e
		}
	}
	return nil
}
func application(r *Record) error {
	h, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	s := r.Spec
	switch runtime.GOOS {
	case "linux":
		r.Launcher = filepath.Join(h, ".local", "share", "applications", id(s)+".desktop")
		program, args := entry(*r)
		icon := ""
		if len(s.Icon) > 0 {
			r.Icon = filepath.Join(h, ".local", "share", "icons", "hicolor", "256x256", "apps", id(s)+".png")
			if e = write(r.Icon, s.Icon, 0644); e != nil {
				return e
			}
			icon = "Icon=" + r.Icon + "\n"
		}
		name := strings.NewReplacer("\n", " ", "\r", " ").Replace(title(s))
		return write(r.Launcher, []byte("[Desktop Entry]\nType=Application\nName="+name+"\nExec="+desktopExec(program, args)+"\n"+icon+"Terminal=false\nCategories=Utility;\n"), 0644)
	case "darwin":
		contents := filepath.Dir(filepath.Dir(r.Binary))
		// The bundle opens through the KXF Launcher: a small script next to the binary.
		executable := id(s)
		if program, args := entry(*r); program != r.Binary {
			executable = id(s) + "-launch"
			script := "#!/bin/sh\nexec " + shQuote(program)
			for _, a := range args {
				script += " " + shQuote(a)
			}
			if e = write(filepath.Join(contents, "MacOS", executable), []byte(script+" \"$@\"\n"), 0755); e != nil {
				return e
			}
		}
		iconKey := ""
		if len(s.ICNS) > 0 {
			if e = write(filepath.Join(contents, "Resources", id(s)+".icns"), s.ICNS, 0644); e != nil {
				return e
			}
			iconKey = `<key>CFBundleIconFile</key><string>` + id(s) + `</string>`
		}
		return write(filepath.Join(contents, "Info.plist"), []byte(`<?xml version="1.0"?><plist version="1.0"><dict><key>CFBundlePackageType</key><string>APPL</string><key>CFBundleExecutable</key><string>`+executable+`</string><key>CFBundleIdentifier</key><string>com.kxf.`+s.Project+`.`+s.Target+`</string><key>CFBundleName</key><string>`+xml(title(s))+`</string><key>CFBundleShortVersionString</key><string>`+xml(s.Version)+`</string>`+iconKey+`</dict></plist>`), 0644)
	case "windows":
		r.Launcher = filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", displayFile(s, "")+".lnk")
		if e = os.MkdirAll(filepath.Dir(r.Launcher), 0755); e != nil {
			return e
		}
		// The shortcut starts the KXF Launcher but shows the application's icon: the
		// executable carries the icon resource embedded by kxf bin.
		program, args := entry(*r)
		return powershell("$s=(New-Object -ComObject WScript.Shell).CreateShortcut(" + ps(r.Launcher) + ");$s.TargetPath=" + ps(program) + ";$s.Arguments=" + ps(winArgs(args)) + ";$s.WorkingDirectory=" + ps(filepath.Dir(r.Binary)) + ";$s.IconLocation=" + ps(r.Binary+",0") + ";$s.Description=" + ps(title(s)) + ";$s.Save()")
	}
	return fmt.Errorf(Text("unsupported host: %s"), runtime.GOOS)
}
func ps(s string) string { return "'" + strings.ReplaceAll(s, "'", "''") + "'" }
func powershell(script string) error {
	u := utf16.Encode([]rune(script))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		b[i*2] = byte(v)
		b[i*2+1] = byte(v >> 8)
	}
	return run("powershell.exe", "-NoProfile", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(b))
}
func xml(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\"", "&quot;", "'", "&apos;").Replace(s)
}
func service(r *Record, save func() error) error {
	h, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	s := r.Spec
	switch runtime.GOOS {
	case "linux":
		r.Service = filepath.Join(h, ".config", "systemd", "user", id(s)+".service")
		if e = save(); e != nil {
			return e
		}
		quote := func(s string) string {
			return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "%", "%%", "$", "$$", "\n", `\n`, "\r", `\r`).Replace(s) + `"`
		}
		program, args := roleEntry(*r, "service", s.ServiceArgs...)
		argv := []string{quote(program)}
		for _, a := range args {
			argv = append(argv, quote(a))
		}
		if e = write(r.Service, []byte("[Unit]\nDescription="+id(s)+"\n[Service]\nExecStart="+strings.Join(argv, " ")+"\nRestart=on-failure\n[Install]\nWantedBy=default.target\n"), 0644); e != nil {
			return e
		}
		if e = run("systemctl", "--user", "daemon-reload"); e != nil {
			return e
		}
		return run("systemctl", "--user", "enable", "--now", id(s)+".service")
	case "darwin":
		r.Service = filepath.Join(h, "Library", "LaunchAgents", id(s)+".plist")
		if e = save(); e != nil {
			return e
		}
		program, args := roleEntry(*r, "service", s.ServiceArgs...)
		a := "<string>" + xml(program) + "</string>"
		for _, v := range args {
			a += "<string>" + xml(v) + "</string>"
		}
		if e = write(r.Service, []byte(`<?xml version="1.0"?><plist version="1.0"><dict><key>Label</key><string>`+id(s)+`</string><key>ProgramArguments</key><array>`+a+`</array><key>RunAtLoad</key><true/><key>KeepAlive</key><true/></dict></plist>`), 0644); e != nil {
			return e
		}
		return run("launchctl", "load", r.Service)
	case "windows":
		host := filepath.Join(filepath.Dir(r.Binary), "kxf-service.exe")
		if len(s.ServiceHost) == 0 {
			return errors.New(Text("Windows service host is missing"))
		}
		if e = write(host, s.ServiceHost, 0755); e != nil {
			return e
		}
		// The service account cannot read the user's profile: the service starts its own copy of
		// the KXF Launcher, next to the binary.
		program, args := r.Binary, s.ServiceArgs
		if r.Entry != "" {
			program = filepath.Join(filepath.Dir(r.Binary), "kxf-launcher.exe")
			if e = placeProgram(program, s.LauncherProgram); e != nil {
				return e
			}
			args = append([]string{"launch", "--role", "service", receiptFile(s), r.Binary}, s.ServiceArgs...)
		}
		argv := winquote(host) + " " + winquote(id(s)) + " " + winquote(program)
		for _, v := range args {
			argv += " " + winquote(v)
		}
		if e = run("sc.exe", "create", id(s), "binPath=", argv, "start=", "auto", "obj=", "NT AUTHORITY\\LocalService", "DisplayName=", title(s)); e != nil {
			return e
		}
		r.Service = id(s)
		if e = save(); e != nil {
			return e
		}
		_ = run("sc.exe", "description", id(s), title(s)+" ("+s.Project+" "+s.Version+")")
		// The service account (LocalService) writes its log under ProgramData\KXF\<service>.
		if pd := os.Getenv("ProgramData"); pd != "" {
			logs := filepath.Join(pd, "KXF", id(s))
			if e = os.MkdirAll(logs, 0755); e == nil {
				_ = run("icacls.exe", logs, "/grant", "*S-1-5-19:(OI)(CI)M")
			}
		}
		_ = run("sc.exe", "failure", id(s), "reset=", "86400", "actions=", "restart/5000/restart/10000/restart/60000")
		if e = run("sc.exe", "start", r.Service); e != nil {
			return e
		}
		// The installation only succeeds when the service is registered in the SCM.
		return run("sc.exe", "query", r.Service)
	}
	return fmt.Errorf(Text("unsupported service host: %s"), runtime.GOOS)
}
func Uninstall(s Spec) error {
	dir, e := root(s)
	if e != nil {
		return e
	}
	b, e := os.ReadFile(filepath.Join(dir, "kxf-install.json"))
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	var r Record
	if e = json.Unmarshal(b, &r); e != nil {
		return e
	}
	h, e := os.UserHomeDir()
	if e != nil {
		return e
	}
	allowedLauncher, allowedService := "", ""
	switch runtime.GOOS {
	case "linux":
		allowedLauncher = filepath.Join(h, ".local/share/applications", id(s)+".desktop")
		allowedService = filepath.Join(h, ".config/systemd/user", id(s)+".service")
	case "darwin":
		allowedService = filepath.Join(h, "Library/LaunchAgents", id(s)+".plist")
	case "windows":
		allowedLauncher = filepath.Join(os.Getenv("APPDATA"), "Microsoft", "Windows", "Start Menu", "Programs", displayFile(r.Spec, "")+".lnk")
		if r.Launcher != "" && filepath.Dir(r.Launcher) == filepath.Dir(allowedLauncher) && strings.EqualFold(filepath.Ext(r.Launcher), ".lnk") {
			allowedLauncher = r.Launcher // also legacy kxf-… names
		}
		allowedService = id(s)
	}
	allowedIcon := ""
	if runtime.GOOS == "linux" {
		allowedIcon = filepath.Join(h, ".local/share/icons/hicolor/256x256/apps", id(s)+".png")
	}
	// Readable launcher names depend on the title and language: check folder and extension.
	allowedUninstall, _ := uninstallLauncher(s)
	if r.UninstallLauncher != "" && filepath.Dir(r.UninstallLauncher) == filepath.Dir(allowedUninstall) && filepath.Ext(r.UninstallLauncher) == filepath.Ext(allowedUninstall) {
		allowedUninstall = r.UninstallLauncher
	}
	if (r.UninstallLauncher != "" && r.UninstallLauncher != allowedUninstall) || (r.UninstallKey != "" && r.UninstallKey != uninstallKey(s)) ||
		(r.Uninstaller != "" && filepath.Dir(r.Uninstaller) != dir && filepath.Dir(r.Uninstaller) != filepath.Join(dir, "Contents", "Resources")) {
		return errors.New(Text("installation receipt identity mismatch"))
	}
	if (r.Launcher != "" && r.Launcher != allowedLauncher) || (r.Service != "" && r.Service != allowedService) || (r.Icon != "" && r.Icon != allowedIcon) {
		return errors.New(Text("installation receipt identity mismatch"))
	}
	if runtime.GOOS == "windows" && r.Binary != filepath.Join(dir, id(s)+".exe") {
		systemDir, err := systemRoot(s)
		if err != nil {
			return err
		}
		if r.Binary != filepath.Join(systemDir, id(s)+".exe") {
			return errors.New(Text("installation receipt identity mismatch"))
		}
	}
	if r.Spec.Project != s.Project || r.Spec.Target != s.Target {
		return errors.New(Text("installation receipt identity mismatch"))
	}
	// Windows: the service named after the installation is removed even when the receipt
	// does not record it (an install interrupted before saving it).
	if r.Service != "" || (runtime.GOOS == "windows" && ServiceRegistered(s)) {
		switch runtime.GOOS {
		case "linux":
			if e = run("systemctl", "--user", "disable", "--now", id(s)+".service"); e != nil {
				return e
			}
		case "darwin":
			if e = run("launchctl", "unload", r.Service); e != nil {
				return e
			}
		case "windows":
			if e = removeWindowsService(id(s), dir, systemDirOf(s)); e != nil {
				return e
			}
		}
	}
	// Nothing of the installation may keep running: the application, its tray client, the
	// service host and its child hold their files open (Windows refuses to delete them).
	stopProcesses(dir, systemDirOf(s))
	if e = unregisterUninstaller(r); e != nil {
		return e
	}
	for _, p := range []string{r.Launcher, r.Service, r.Icon} {
		if p == "" || (runtime.GOOS == "windows" && p == r.Service) {
			continue
		}
		if e = os.Remove(p); e != nil && !os.IsNotExist(e) {
			return e
		}
	}
	if runtime.GOOS == "windows" && r.Binary != filepath.Join(dir, id(s)+".exe") {
		systemDir, err := systemRoot(s)
		if err != nil {
			return err
		}
		if e = removeAll(systemDir); e != nil {
			return e
		}
	}
	if e = rescue(s, dir); e != nil {
		return e
	}
	if e = removeAll(dir); e != nil {
		return e
	}
	if r.Service != "" && runtime.GOOS == "linux" {
		return run("systemctl", "--user", "daemon-reload")
	}
	return nil
}

// Text translates CLI-owned messages; subprocess diagnostics retain their original language.
func Text(message string) string {
	language := os.Getenv("KXF_LANG")
	if language == "" {
		language = os.Getenv("LC_ALL")
	}
	if language == "" {
		language = os.Getenv("LANG")
	}
	if language == "" || strings.HasPrefix(language, "pt") {
		if translated, ok := messages[message]; ok {
			return translated
		}
	}
	return message
}

func systemRoot(s Spec) (string, error) {
	base := os.Getenv("ProgramFiles")
	if base == "" {
		return "", errors.New(Text("ProgramFiles is missing; run from a Windows session"))
	}
	return filepath.Join(base, "KXF", id(s)), nil
}

func winquote(s string) string {
	var b strings.Builder
	b.WriteByte('"')
	slashes := 0
	for _, c := range s {
		if c == '\\' {
			slashes++
			continue
		}
		if c == '"' {
			b.WriteString(strings.Repeat("\\", slashes*2+1))
		} else {
			b.WriteString(strings.Repeat("\\", slashes))
		}
		slashes = 0
		b.WriteRune(c)
	}
	b.WriteString(strings.Repeat("\\", slashes*2))
	b.WriteByte('"')
	return b.String()
}

// Installed returns the installation receipt, or an error when the target is not installed.
func Installed(s Spec) (Record, error) {
	var r Record
	dir, e := root(s)
	if e != nil {
		return r, e
	}
	b, e := os.ReadFile(filepath.Join(dir, "kxf-install.json"))
	if e != nil {
		return r, e
	}
	return r, json.Unmarshal(b, &r)
}

// Launch starts the installed application without waiting for it.
func Launch(r Record, args ...string) error {
	var cmd *exec.Cmd
	if program, full := entry(r, args...); program != r.Binary && (len(args) > 0 || runtime.GOOS != "darwin") {
		cmd = exec.Command(program, full...) // through the KXF Launcher
	} else if len(args) > 0 {
		cmd = exec.Command(r.Binary, args...)
	} else if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", filepath.Dir(filepath.Dir(filepath.Dir(r.Binary))))
	} else {
		cmd = exec.Command(r.Binary)
		cmd.Dir = filepath.Dir(r.Binary)
	}
	if !mayExecute(cmd.Path) {
		return errors.New(Text("open the application from its shortcut: an installer with administrator rights does not run a KXF program that was already in the user's folder"))
	}
	detach(cmd)
	if e := cmd.Start(); e != nil {
		return e
	}
	return cmd.Process.Release()
}

func jsonIndent(r Record) ([]byte, error) { return json.MarshalIndent(r, "", "  ") }

// displayFile is the human-readable file name of a launcher: the title (plus suffix) without
// characters that Windows and macOS refuse in file names.
func displayFile(s Spec, suffix string) string {
	name := strings.TrimSpace(title(s) + suffix)
	name = strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return -1
		}
		return r
	}, name)
	name = strings.Trim(name, ". ")
	if name == "" {
		return id(s)
	}
	return name
}

// ServiceRegistered reports whether the Windows service of the installation exists.
func ServiceRegistered(s Spec) bool {
	return runtime.GOOS == "windows" && run("sc.exe", "query", id(s)) == nil
}

// removeWindowsService stops and deletes the service. A stop that fails or times out does
// not keep the service registered: its processes are ended and it is deleted anyway. A
// service Windows only marks for deletion (a Services or Task Manager window keeps it
// open) disappears when that window closes.
func removeWindowsService(name string, dirs ...string) error {
	_ = powershell("$s=Get-Service -Name " + ps(name) + " -ErrorAction SilentlyContinue;if($s -and $s.Status -ne 'Stopped'){try{$s.Stop();$s.WaitForStatus('Stopped',[TimeSpan]::FromSeconds(20))}catch{}}")
	stopProcesses(dirs...)
	if e := run("sc.exe", "delete", name); e != nil {
		msg := e.Error()
		// 1060: does not exist; 1072: already marked for deletion.
		if !strings.Contains(msg, "1060") && !strings.Contains(msg, "1072") {
			return e
		}
	}
	for i := 0; i < 20; i++ {
		if e := run("sc.exe", "query", name); e != nil && strings.Contains(e.Error(), "1060") {
			return nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return nil // marked for deletion: removed when the windows that hold it close
}
