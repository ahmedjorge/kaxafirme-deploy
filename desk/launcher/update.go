package main

// Atualização dos binários a partir de um repositório público de releases (multi-projeto).
//
// Convenção do repositório (ver brainsoft-releases/README.md):
//   tag    <projeto>-v<versão>                     ex.: kaxafirme-desk-v1.4.0
//   assets <projeto>-<versão>-<windows|linux>-amd64.zip   pacote (caminhos relativos à pasta de instalação)
//          SHA256SUMS                              "<sha256>  <ficheiro>" por linha
//
// A pasta de instalação tem um version.json {"project","version","repo"} (escrito pelo build).
// Sem version.json, ou com KAXAFIRME_UPDATE=off, não há verificação.

import (
	"archive/zip"
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const defaultAPI = "https://api.github.com"

// platform: windows-amd64 | linux-amd64 (sufixo do pacote da release).
var platform = runtime.GOOS + "-" + runtime.GOARCH

// Diretórios substituídos como um todo (sem ficheiros órfãos); o resto é substituído ficheiro a ficheiro.
var replaceDirs = map[string]bool{"bin": true, "web": true, "desktop": true, "backend": true}

// Nunca tocados pelo pacote: dados, dependências e a configuração gerada na instalação.
// (os dados e segredos vivem no diretório de estado, fora da pasta de instalação).
var protected = []string{"data", "deps", "logs", "state", "config/supervisor.json", "config/state-dir", "config/install-mode", ".update"}

type installed struct {
	Project string `json:"project"`
	Version string `json:"version"`
	Repo    string `json:"repo"`
}

type asset struct {
	Name   string `json:"name"`
	URL    string `json:"browser_download_url"`
	APIURL string `json:"url"` // usado com token (repositórios privados: Accept octet-stream)
}

// downloadURL: com token usa o endpoint da API do asset (o único que aceita autenticação em repositórios privados).
func (a asset) downloadURL() (string, string) {
	if os.Getenv("KAXAFIRME_UPDATE_TOKEN") != "" && a.APIURL != "" {
		return a.APIURL, "application/octet-stream"
	}
	return a.URL, "application/vnd.github+json"
}

type release struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
	version    string
}

func versionFile(p Paths) string { return filepath.Join(p.Root, "version.json") }

func readInstalled(p Paths) (installed, error) {
	var in installed
	b, err := os.ReadFile(versionFile(p))
	if err != nil {
		return in, err
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return in, err
	}
	if v := os.Getenv("KAXAFIRME_UPDATE_REPO"); v != "" {
		in.Repo = v
	}
	if in.Project == "" || in.Repo == "" {
		return in, errors.New("version.json sem project/repo")
	}
	return in, nil
}

// compareVersions compara "1.2.3.4" / "v1.2" numericamente; partes em falta valem 0.
func compareVersions(a, b string) int {
	pa, pb := versionParts(a), versionParts(b)
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x = pa[i]
		}
		if i < len(pb) {
			y = pb[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

func versionParts(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	var out []int
	for _, s := range strings.Split(v, ".") {
		n, _ := strconv.Atoi(s)
		out = append(out, n)
	}
	return out
}

func apiBase() string {
	if v := os.Getenv("KAXAFIRME_UPDATE_API"); v != "" {
		return strings.TrimRight(v, "/")
	}
	return defaultAPI
}

func httpGet(url string, timeout time.Duration) (*http.Response, error) {
	return httpGetAccept(url, "application/vnd.github+json", timeout)
}

func httpGetAccept(url, accept string, timeout time.Duration) (*http.Response, error) {
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "kaxafirme-desk-launcher")
	if t := os.Getenv("KAXAFIRME_UPDATE_TOKEN"); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	r, err := (&http.Client{Timeout: timeout}).Do(req)
	if err != nil {
		return nil, err
	}
	if r.StatusCode != 200 {
		r.Body.Close()
		return nil, fmt.Errorf("%s → HTTP %d", url, r.StatusCode)
	}
	return r, nil
}

// latestRelease devolve a release estável mais recente do projeto (tag "<projeto>-v…").
func latestRelease(in installed) (*release, error) {
	r, err := httpGet(fmt.Sprintf("%s/repos/%s/releases?per_page=100", apiBase(), in.Repo), 15*time.Second)
	if err != nil {
		return nil, err
	}
	defer r.Body.Close()
	var all []release
	if err := json.NewDecoder(r.Body).Decode(&all); err != nil {
		return nil, err
	}
	prefix := in.Project + "-v"
	var best *release
	for i := range all {
		rel := &all[i]
		if rel.Draft || rel.Prerelease || !strings.HasPrefix(rel.Tag, prefix) {
			continue
		}
		rel.version = strings.TrimPrefix(rel.Tag, prefix)
		if best == nil || compareVersions(rel.version, best.version) > 0 {
			best = rel
		}
	}
	return best, nil
}

// latestReleaseRetry repete a consulta (3 tentativas, 1 s e 3 s de pausa) para que uma falha de rede passageira no
// arranque não faça saltar uma atualização disponível. Erros 401/403/404 não se repetem: o repositório é privado
// ou não existe e só um token resolve.
func latestReleaseRetry(in installed) (*release, error) {
	var err error
	for i, pause := range []time.Duration{0, time.Second, 3 * time.Second} {
		if i > 0 {
			time.Sleep(pause)
		}
		var rel *release
		if rel, err = latestRelease(in); err == nil {
			return rel, nil
		}
		for _, code := range []string{"HTTP 401", "HTTP 403", "HTTP 404"} {
			if strings.Contains(err.Error(), code) {
				return nil, fmt.Errorf("%w — repositório de releases privado ou inexistente: defina %s com um token de leitura", err, "KAXAFIRME_UPDATE_TOKEN")
			}
		}
	}
	return nil, err
}

// findUpdate devolve a release a aplicar, ou nil se a instalação já está atualizada / sem suporte.
func findUpdate(p Paths) (*installed, *release) {
	if strings.EqualFold(os.Getenv("KAXAFIRME_UPDATE"), "off") {
		return nil, nil
	}
	in, err := readInstalled(p)
	if err != nil {
		log.Printf("atualizações desativadas: %v", err)
		return nil, nil
	}
	rel, err := latestReleaseRetry(in)
	if err != nil {
		log.Printf("não foi possível consultar atualizações (a continuar offline): %v", err)
		return nil, nil
	}
	if rel == nil || compareVersions(rel.version, in.Version) <= 0 {
		log.Printf("sem atualizações (instalada %s)", in.Version)
		return nil, nil
	}
	return &in, rel
}

func writable(dir string) bool {
	f, err := os.CreateTemp(dir, ".wtest")
	if err != nil {
		return false
	}
	f.Close()
	os.Remove(f.Name())
	return true
}

// runUpdateElevated corre `--update` com elevação (UAC) quando a pasta de instalação não é gravável.
func runUpdateElevated() error { return runElevated(exePath(), "--update") }

// downloadVerified descarrega o pacote para dir e confirma o sha256 contra o SHA256SUMS da mesma release.
func downloadVerified(rel *release, dir string, progress func(pct int)) (string, error) {
	var pkg, sums *asset
	for i := range rel.Assets {
		a := &rel.Assets[i]
		switch {
		case a.Name == "SHA256SUMS":
			sums = a
		case strings.HasSuffix(a.Name, "-"+platform+".zip") && strings.HasPrefix(a.Name, strings.SplitN(rel.Tag, "-v", 2)[0]+"-"):
			pkg = a
		}
	}
	if pkg == nil || sums == nil {
		return "", errors.New("release sem pacote ou SHA256SUMS")
	}
	sumsURL, sumsAccept := sums.downloadURL()
	r, err := httpGetAccept(sumsURL, sumsAccept, 30*time.Second)
	if err != nil {
		return "", err
	}
	want := ""
	sc := bufio.NewScanner(r.Body)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == pkg.Name {
			want = strings.ToLower(f[0])
		}
	}
	r.Body.Close()
	if want == "" {
		return "", fmt.Errorf("SHA256SUMS não lista %s", pkg.Name)
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, pkg.Name)
	pkgURL, pkgAccept := pkg.downloadURL()
	resp, err := httpGetAccept(pkgURL, pkgAccept, 15*time.Minute)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	f, err := os.Create(dst)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	var done int64
	last := -1
	buf := make([]byte, 256*1024)
	for {
		n, rerr := resp.Body.Read(buf)
		if n > 0 {
			f.Write(buf[:n])
			h.Write(buf[:n])
			done += int64(n)
			if resp.ContentLength > 0 {
				if pct := int(done * 100 / resp.ContentLength); pct != last {
					last = pct
					progress(pct)
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			f.Close()
			return "", rerr
		}
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != want {
		os.Remove(dst)
		return "", fmt.Errorf("sha256 inválido para %s (esperado %s, obtido %s)", pkg.Name, want, got)
	}
	return dst, nil
}

func isProtected(rel string) bool {
	rel = filepath.ToSlash(rel)
	for _, p := range protected {
		if rel == p || strings.HasPrefix(rel, p+"/") {
			return true
		}
	}
	return false
}

// extractZip extrai para dest recusando caminhos fora de dest (zip-slip) e caminhos protegidos.
func extractZip(zipPath, dest string) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer zr.Close()
	base := filepath.Clean(dest) + string(os.PathSeparator)
	for _, f := range zr.File {
		name := filepath.ToSlash(f.Name)
		if name == "" || strings.HasPrefix(name, "/") || strings.Contains(name, "..") || strings.Contains(name, ":") {
			return fmt.Errorf("caminho inválido no pacote: %q", f.Name)
		}
		if isProtected(name) {
			continue
		}
		target := filepath.Join(dest, filepath.FromSlash(name))
		if !strings.HasPrefix(target, base) {
			return fmt.Errorf("caminho fora do destino: %q", f.Name)
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return err
			}
			continue
		}
		if !f.Mode().IsRegular() {
			return fmt.Errorf("entrada não regular no pacote: %q", f.Name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		if err := copyZipFile(f, target); err != nil {
			return err
		}
	}
	return nil
}

func copyZipFile(f *zip.File, target string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

type swap struct {
	dst, backup string
	hadOld      bool
}

// applyStage troca os ficheiros de stage para root. Cada destino existente passa a <destino>.old;
// em qualquer erro tudo é revertido. Devolve os backups para limpeza após sucesso.
func applyStage(stage, root string) (swaps []swap, err error) {
	rollback := func() {
		for i := len(swaps) - 1; i >= 0; i-- {
			s := swaps[i]
			os.RemoveAll(s.dst)
			if s.hadOld {
				os.Rename(s.backup, s.dst)
			}
		}
	}
	entries, err := os.ReadDir(stage)
	if err != nil {
		return nil, err
	}
	move := func(src, dst string) error {
		s := swap{dst: dst, backup: dst + ".old"}
		os.RemoveAll(s.backup)
		if _, e := os.Lstat(dst); e == nil {
			if e := os.Rename(dst, s.backup); e != nil {
				return e
			}
			s.hadOld = true
		}
		swaps = append(swaps, s)
		if e := os.MkdirAll(filepath.Dir(dst), 0o755); e != nil {
			return e
		}
		return os.Rename(src, dst)
	}
	for _, e := range entries {
		if e.IsDir() && replaceDirs[e.Name()] {
			if err = move(filepath.Join(stage, e.Name()), filepath.Join(root, e.Name())); err != nil {
				rollback()
				return nil, err
			}
			continue
		}
		walkErr := filepath.WalkDir(filepath.Join(stage, e.Name()), func(path string, d os.DirEntry, werr error) error {
			if werr != nil || d.IsDir() {
				return werr
			}
			rel, _ := filepath.Rel(stage, path)
			return move(path, filepath.Join(root, rel))
		})
		if walkErr != nil {
			rollback()
			return nil, walkErr
		}
	}
	return swaps, nil
}

func cleanupSwaps(swaps []swap) {
	for _, s := range swaps {
		if s.hadOld {
			os.RemoveAll(s.backup)
		}
	}
}

// cleanOldBackups remove sobras *.old de atualizações anteriores (ex.: do launcher, que estava em uso).
func cleanOldBackups(root string) {
	for _, name := range []string{launcherName() + ".old", "bin.old", "web.old", "desktop.old", "backend.old"} {
		os.RemoveAll(filepath.Join(root, name))
	}
	os.RemoveAll(filepath.Join(root, ".update"))
}

// regenerateSupervisorConfig recria config/supervisor.json a partir do template atualizado (${ROOT} pré-substituído).
func regenerateSupervisorConfig(root string) error {
	b, err := os.ReadFile(filepath.Join(root, "config", "supervisor.template.json"))
	if err != nil {
		return nil // pacote sem template: mantém a configuração existente
	}
	out := strings.ReplaceAll(string(b), "${ROOT}", filepath.ToSlash(root))
	return os.WriteFile(filepath.Join(root, "config", "supervisor.json"), []byte(out), 0o644)
}

// applyUpdate descarrega, verifica e aplica rel. Os serviços têm de estar parados.
func applyUpdate(p Paths, in installed, rel *release, progress func(string)) error {
	work := filepath.Join(p.Root, ".update", rel.Tag)
	os.RemoveAll(filepath.Join(p.Root, ".update"))
	defer os.RemoveAll(filepath.Join(p.Root, ".update"))
	progress("A descarregar a versão " + rel.version + "…")
	zipPath, err := downloadVerified(rel, work, func(pct int) { progress(fmt.Sprintf("A descarregar a versão %s… %d%%", rel.version, pct)) })
	if err != nil {
		return err
	}
	progress("A preparar a atualização…")
	stage := filepath.Join(work, "stage")
	if err := extractZip(zipPath, stage); err != nil {
		return err
	}
	progress("A aplicar a versão " + rel.version + "…")
	swaps, err := applyStage(stage, p.Root)
	if err != nil {
		return err
	}
	if err := regenerateSupervisorConfig(p.Root); err != nil {
		log.Printf("aviso: supervisor.json não regenerado: %v", err)
	}
	vb, _ := json.Marshal(installed{Project: in.Project, Version: rel.version, Repo: in.Repo})
	os.WriteFile(versionFile(p), vb, 0o644)
	cleanupSwaps(swaps)
	log.Printf("atualizado %s → %s", in.Version, rel.version)
	return nil
}

// updateBeforeStart é chamado pelo launcher antes de arrancar os serviços. Nunca é fatal.
// Devolve true quando uma atualização foi aplicada (o launcher deve então reiniciar-se com os ficheiros novos).
func updateBeforeStart(p Paths, sp *splash) bool {
	cleanOldBackups(p.Root)
	sp.update("A procurar atualizações…")
	in, rel := findUpdate(p)
	if rel == nil {
		return false
	}
	log.Printf("nova versão %s disponível (instalada %s)", rel.version, in.Version)
	sp.update("A parar os serviços para atualizar…")
	if err := stopServices(p); err != nil {
		log.Printf("atualização adiada: %v", err)
		return false
	}
	if writable(p.Root) {
		if err := applyUpdate(p, *in, rel, sp.update); err != nil {
			log.Printf("atualização falhou (a continuar com a versão instalada): %v", err)
			return false
		}
		return true
	}
	sp.update("A aguardar autorização para atualizar…")
	if err := runUpdateElevated(); err != nil {
		log.Printf("atualização elevada falhou/recusada: %v", err)
		return false
	}
	return true
}

// runUpdate (modo --update, elevado): consulta, pára serviços e aplica.
func runUpdate(p Paths) error {
	in, rel := findUpdate(p)
	if rel == nil {
		return nil
	}
	if err := stopServices(p); err != nil {
		return err
	}
	return applyUpdate(p, *in, rel, func(m string) { log.Print(m) })
}
