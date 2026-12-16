//go:build windows

package updaterkit

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

// ui opens the KXF Updater window: a native application window drawn by the system's
// WebView2 engine (Windows 10/11), not the browser. Without WebView2 a message explains it.
func ui(pending bool) int {
	single, err := windows.CreateMutex(nil, false, windows.StringToUTF16Ptr(`Local\KXFUpdaterWindow`))
	if err == windows.ERROR_ALREADY_EXISTS {
		focusExisting()
		return 0
	}
	if single != 0 {
		defer windows.CloseHandle(single)
	}
	local := os.Getenv("LOCALAPPDATA")
	u := newUpdater(logFile(filepath.Join(local, "KXF")), true)
	lang := uiLanguage(windowsLanguage())
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(local, "KXF", "updater-window"),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: map[string]string{"pt": "Atualizações KaxaFirme", "en": "KaxaFirme Updates"}[lang],
			Width: 920, Height: 660, Center: true,
		},
	})
	if w == nil {
		WindowsSystem{}.Ask("KXF Updater", map[string]string{
			"pt": "Esta janela precisa do Microsoft Edge WebView2 Runtime. Instale-o a partir de https://go.microsoft.com/fwlink/p/?LinkId=2124703 e volte a abrir o KXF Updater.",
			"en": "This window needs the Microsoft Edge WebView2 Runtime. Install it from https://go.microsoft.com/fwlink/p/?LinkId=2124703 and open KXF Updater again.",
		}[lang])
		return 1
	}
	defer w.Destroy()
	setWindowIcon(uintptr(w.Window()))
	b := &bridge{u: u, lang: lang, pending: pending}
	if pending {
		w.SetTitle(map[string]string{"pt": "Novas versões — KaxaFirme", "en": "New versions — KaxaFirme"}[lang])
	}
	b.emit = func(kind string, data any) {
		w.Dispatch(func() { w.Eval("window.kxfEvent(" + jsString(kind) + "," + jsJSON(data) + ")") })
	}
	b.delegate = func(r Receipt) bool { return !userWritable(r) }
	b.logs = func() {
		dir := stateDir()
		if _, err := os.Stat(filepath.Join(dir, "updater.log")); err != nil {
			dir = filepath.Join(local, "KXF")
		}
		_ = exec.Command("explorer.exe", dir).Start()
	}
	_ = w.Bind("kxf_request", func(raw string) { b.handle(raw) })
	b.close = func() { w.Dispatch(w.Terminate) }
	if pending {
		w.SetSize(620, 560, webview2.HintNone)
	}
	w.SetSize(560, 420, webview2.HintMin)
	w.SetHtml(page())
	w.Run()
	return 0
}

// userWritable: the application (no service) lives in the user's own folder, so this
// process applies the update; services and system folders are updated by the service.
func userWritable(r Receipt) bool {
	local := strings.ToLower(filepath.Clean(os.Getenv("LOCALAPPDATA")))
	return r.Service == "" && local != "." && strings.HasPrefix(strings.ToLower(filepath.Clean(r.Binary)), local+`\`)
}

func setWindowIcon(hwnd uintptr) {
	module, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetModuleHandleW").Call(0)
	name, _ := syscall.UTF16PtrFromString("APPICON")
	load := user32.NewProc("LoadImageW")
	send := user32.NewProc("SendMessageW")
	const imageIcon, lrShared, wmSetIcon = 1, 0x8000, 0x0080
	big, _, _ := load.Call(module, uintptr(unsafe.Pointer(name)), imageIcon, 48, 48, lrShared)
	small, _, _ := load.Call(module, uintptr(unsafe.Pointer(name)), imageIcon, 16, 16, lrShared)
	if big != 0 {
		send.Call(hwnd, wmSetIcon, 1, big)
	}
	if small != 0 {
		send.Call(hwnd, wmSetIcon, 0, small)
	}
}

// focusExisting brings the open KXF Updater window to the front.
func focusExisting() {
	class, _ := syscall.UTF16PtrFromString("webview")
	for _, t := range []string{"Atualizações KaxaFirme", "KaxaFirme Updates", "Novas versões — KaxaFirme", "New versions — KaxaFirme"} {
		title, _ := syscall.UTF16PtrFromString(t)
		h, _, _ := user32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(class)), uintptr(unsafe.Pointer(title)))
		if h != 0 {
			user32.NewProc("ShowWindow").Call(h, 9) // SW_RESTORE
			user32.NewProc("SetForegroundWindow").Call(h)
			return
		}
	}
}

func windowsLanguage() string {
	r, _, _ := windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	if r&0x3ff == 0x16 {
		return "pt"
	}
	return "en"
}
