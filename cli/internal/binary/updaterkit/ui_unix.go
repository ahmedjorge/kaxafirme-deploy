//go:build !windows

package updaterkit

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// ui on Linux and macOS: the system dialogs (zenity, kdialog or AppleScript) list the KXF
// applications, and the chosen ones are updated in this process (the user owns them).
func ui(pending bool) int {
	u := newUpdater(logFile(stateDir()), true)
	lang := uiLanguage(os.Getenv("LANG"))
	t := func(pt, en string) string {
		if lang == "en" {
			return en
		}
		return pt
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	apps := u.Inventory(ctx, !pending)
	title := t("Atualizações KaxaFirme", "KaxaFirme Updates")
	if pending {
		return offer(u, ctx, apps, t)
	}
	if len(apps) == 0 {
		dialog(title, t("Nenhuma aplicação KXF instalada.", "No KXF applications installed."))
		return 0
	}
	mode := map[string]string{"application": t("Aplicação", "Application"), "service": t("Serviço", "Service"), "both": t("Aplicação e serviço", "Application and service")}
	var rows [][]string
	for _, a := range apps {
		state := t("Parada", "Stopped")
		if a.Running || a.ServiceRunning {
			state = t("Em execução", "Running")
		}
		latest := t("Atualizada", "Up to date")
		switch {
		case a.Available:
			latest = t("Disponível ", "Available ") + a.Latest
		case !a.Updates:
			latest = t("Sem atualizações automáticas", "No automatic updates")
		case a.Error != "":
			latest = t("Sem ligação", "Offline")
		}
		rows = append(rows, []string{a.ID, a.Title, a.Version, mode[a.Mode], state, latest})
	}
	chosen := chooseApps(title, t("Selecione as aplicações a atualizar:", "Select the applications to update:"), t, rows, apps)
	var done []string
	for _, id := range chosen {
		if err := u.UpdateNow(ctx, id, nil); err != nil {
			dialog(title, fmt.Sprintf("%s: %v", id, err))
			continue
		}
		done = append(done, id)
	}
	if len(done) > 0 {
		dialog(title, t("Atualização concluída: ", "Updated: ")+strings.Join(done, ", "))
	}
	return 0
}

func chooseApps(title, text string, t func(string, string) string, rows [][]string, apps []App) []string {
	if runtime.GOOS == "linux" {
		if _, err := exec.LookPath("zenity"); err == nil {
			args := []string{"--list", "--checklist", "--title", title, "--text", text, "--width", "820", "--height", "420", "--separator", "\n",
				"--column", "", "--column", "id", "--column", t("Aplicação", "Application"), "--column", t("Versão", "Version"),
				"--column", t("Tipo", "Type"), "--column", t("Estado", "State"), "--column", t("Atualização", "Update"), "--hide-column", "2", "--print-column", "2",
				"--ok-label", t("Atualizar", "Update"), "--cancel-label", t("Fechar", "Close")}
			for i, r := range rows {
				args = append(args, fmt.Sprint(apps[i].Available))
				args = append(args, r...)
			}
			out, err := exec.Command("zenity", args...).Output()
			if err != nil {
				return nil
			}
			return strings.Fields(string(out))
		}
	}
	var lines []string
	for _, r := range rows {
		lines = append(lines, strings.Join(r[1:], " · "))
	}
	dialog(title, strings.Join(lines, "\n"))
	var ids []string
	for _, a := range apps {
		if a.Available {
			ids = append(ids, a.ID)
		}
	}
	if len(ids) > 0 && !confirm(title, t("Instalar as atualizações disponíveis?", "Install the available updates?")) {
		return nil
	}
	return ids
}

func dialog(title, text string) {
	switch {
	case runtime.GOOS == "darwin":
		_ = exec.Command("osascript", "-e", `display dialog `+appleQuote(text)+` with title `+appleQuote(title)+` buttons {"OK"} default button 1`).Run()
	case has("zenity"):
		_ = exec.Command("zenity", "--info", "--title", title, "--text", text, "--width", "520").Run()
	case has("kdialog"):
		_ = exec.Command("kdialog", "--title", title, "--msgbox", text).Run()
	default:
		fmt.Println(text)
	}
}

func confirm(title, text string) bool {
	switch {
	case runtime.GOOS == "darwin":
		return exec.Command("osascript", "-e", `display dialog `+appleQuote(text)+` with title `+appleQuote(title)).Run() == nil
	case has("zenity"):
		return exec.Command("zenity", "--question", "--title", title, "--text", text).Run() == nil
	case has("kdialog"):
		return exec.Command("kdialog", "--title", title, "--yesno", text).Run() == nil
	}
	return false
}

func has(tool string) bool { _, err := exec.LookPath(tool); return err == nil }

func appleQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// offer is the «new versions» window on Linux and macOS: the on-demand updates waiting, all
// selected; the chosen ones are installed now and the others postponed until the next start.
func offer(u *Updater, ctx context.Context, apps []App, t func(string, string) string) int {
	waiting := map[string]bool{}
	for _, r := range u.Pending() {
		waiting[r.ID()] = true
	}
	var list []App
	var rows [][]string
	for _, a := range apps {
		if !waiting[a.ID] {
			continue
		}
		st := u.LoadState(a.ID)
		a.Available, a.Latest = true, st.Version
		list = append(list, a)
		rows = append(rows, []string{a.ID, a.Title, a.Version, a.Mode, "", t("Nova versão ", "New version ") + st.Version})
	}
	if len(list) == 0 {
		return 0
	}
	title := t("Novas versões disponíveis", "New versions available")
	chosen := chooseApps(title, t("Há novas versões das suas aplicações KaxaFirme. Escolha o que instalar agora; o resto fica para mais tarde.",
		"New versions of your KaxaFirme applications are ready. Choose what to install now; the rest waits for later."), t, rows, list)
	picked := map[string]bool{}
	for _, id := range chosen {
		picked[id] = true
		if err := u.UpdateNow(ctx, id, nil); err != nil {
			dialog(title, fmt.Sprintf("%s: %v", id, err))
		}
	}
	for _, a := range list {
		if !picked[a.ID] {
			_ = u.Decline(a.ID)
		}
	}
	return 0
}
