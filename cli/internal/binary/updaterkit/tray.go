//go:build windows || linux

package updaterkit

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"fyne.io/systray"
)

//go:embed ui/kxf.ico
var trayICO []byte

// runTray shows the KXF Updater icon in the notification area while work runs (the
// Windows session agent, or the Linux login agent). «Close» hides only the icon.
func runTray(u *Updater, work func()) {
	lang := uiLanguage(trayLanguage())
	t := func(pt, en string) string {
		if lang == "en" {
			return en
		}
		return pt
	}
	go work()
	systray.Run(func() {
		if runtime.GOOS == "windows" {
			systray.SetIcon(trayICO)
		} else {
			systray.SetIcon(uiLogo)
		}
		systray.SetTitle("KXF Updater")
		systray.SetTooltip(t("Atualizações KaxaFirme", "KaxaFirme Updates"))
		status := systray.AddMenuItem(t("Aplicações atualizadas", "Applications up to date"), "")
		status.Disable()
		systray.AddSeparator()
		open := systray.AddMenuItem(t("Abrir KXF Updater", "Open KXF Updater"), "")
		check := systray.AddMenuItem(t("Procurar atualizações agora", "Check for updates now"), "")
		systray.AddSeparator()
		quit := systray.AddMenuItem(t("Fechar ícone", "Close icon"), t("As atualizações continuam no serviço", "Updates continue in the service"))
		systray.SetOnTapped(openWindow)
		refresh := func() {
			n := 0
			for _, r := range u.Sys.Receipts() {
				st := u.LoadState(r.ID())
				if st.Version != "" && Newer(st.Version, r.Spec.Version) && st.Status != "applied" {
					n++
				}
			}
			switch n {
			case 0:
				status.SetTitle(t("Aplicações atualizadas", "Applications up to date"))
				systray.SetTooltip(t("Atualizações KaxaFirme — tudo atualizado", "KaxaFirme Updates — all up to date"))
			default:
				label := fmt.Sprintf(t("%d atualizações disponíveis", "%d updates available"), n)
				if n == 1 {
					label = t("1 atualização disponível", "1 update available")
				}
				status.SetTitle(label)
				systray.SetTooltip("KXF Updater — " + label)
			}
		}
		refresh()
		go func() {
			tick := time.NewTicker(time.Minute)
			defer tick.Stop()
			for {
				select {
				case <-open.ClickedCh:
					openWindow()
				case <-check.ClickedCh:
					// The window checks the releases at once and shows the result.
					_ = u.Trigger()
					openWindow()
				case <-quit.ClickedCh:
					systray.Quit()
					return
				case <-tick.C:
					refresh()
				}
			}
		}()
	}, func() {})
}

// openWindow starts the KXF Updater window (a separate process; it keeps one window).
func openWindow() {
	self, err := os.Executable()
	if err != nil {
		return
	}
	cmd := exec.Command(self, "ui")
	detachProcess(cmd)
	_ = cmd.Start()
}
