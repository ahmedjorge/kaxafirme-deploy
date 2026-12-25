// Package guard stops a `git push` that would publish Docker credentials, or bring back a history that was
// rewritten to remove them. kxf installs it as the pre-push hook of the repositories where it runs.
package guard

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path"
	"strings"
)

// Blocked is the exit code of a refused push. The hook only stops the push on this code, so an older kxf
// without this command never blocks anyone.
const Blocked = 3

// credentialPaths are the files worth opening. A config.json is refused only when it has Docker credentials.
var credentialPaths = []string{":(top,glob)**/config.json", ":(top,glob)**/.kaxf/**", ":(top,glob)**/.promote/**"}

type finding struct {
	commit, path string // path is empty for a commit of a replaced history
}

// PrePush implements the git pre-push hook: args are the remote's name and URL, and each line of stdin is
// "<local ref> <local id> <remote ref> <remote id>".
func PrePush(args []string, getenv func(string) string, stdin io.Reader, stderr io.Writer) int {
	say := func(pt, en string) string { return choose(getenv, pt, en) }
	if len(args) != 2 {
		fmt.Fprintln(stderr, "usage: kxf guard pre-push <remote> <url>")
		return 2
	}
	found, err := check(args[1], stdin)
	if err != nil {
		fmt.Fprintf(stderr, "kaxf: %s: %v\n", say("não foi possível verificar o envio, por isso foi recusado",
			"the push could not be checked, so it was refused"), err)
		return Blocked
	}
	if len(found) == 0 {
		return 0
	}
	fmt.Fprintln(stderr, say("❌ kaxf: envio recusado, leva credenciais para o servidor git.",
		"❌ kaxf: push refused, it takes credentials to the git server."))
	old, files := false, false
	for i, f := range found {
		if f.path == "" {
			old = true
		} else {
			files = true
		}
		if i == 10 {
			fmt.Fprintf(stderr, "   … +%d\n", len(found)-i)
		}
		if i < 10 {
			what := f.path
			if what == "" {
				what = say("histórico antigo, já substituído", "old history, already replaced")
			}
			fmt.Fprintf(stderr, "   %.10s  %s\n", f.commit, what)
		}
	}
	if old {
		fmt.Fprintln(stderr, say(`
O histórico deste repositório foi reescrito para retirar uma senha, e esta cópia ainda tem o antigo.
Não use «git pull». Guarde o que não enviou e passe para o histórico novo:
   git stash
   git fetch origin
   git reset --hard origin/<branch>      apaga os commits locais dessa branch
   git stash pop
Se tem commits por enviar, ou outras branches e etiquetas antigas, clone de novo e copie-os para lá.`, `
The history of this repository was rewritten to remove a password, and this copy still has the old one.
Do not use "git pull". Save your unpushed work and move to the new history:
   git stash
   git fetch origin
   git reset --hard origin/<branch>      discards the local commits of that branch
   git stash pop
If you have unpushed commits, or other old branches and tags, clone again and copy them there.`))
	}
	if files {
		fmt.Fprintln(stderr, say(`
Retire os ficheiros também dos commits: apagá-los num commit novo não chega.
   git fetch                             se o servidor já os tem, basta isto
   git reset --soft <commit anterior>    desfaz os commits e mantém os ficheiros
   git rm -r --cached <ficheiro>         e acrescente-o ao .gitignore
   git commit`, `
Remove the files from the commits too: deleting them in a new commit is not enough.
   git fetch                             enough when the server already has them
   git reset --soft <commit before>      undoes the commits and keeps the files
   git rm -r --cached <file>             and add it to .gitignore
   git commit`))
	}
	return Blocked
}

func check(url string, stdin io.Reader) ([]finding, error) {
	var local, remote []string
	asked := false // a ref whose current commit on the server is unknown here
	lines := bufio.NewScanner(stdin)
	for lines.Scan() {
		f := strings.Fields(lines.Text())
		if len(f) != 4 || isZero(f[1]) { // deleting a ref sends nothing
			continue
		}
		local = append(local, f[1])
		if !isZero(f[3]) {
			remote = append(remote, f[3])
		}
	}
	if err := lines.Err(); err != nil {
		return nil, err
	}
	if len(local) == 0 {
		return nil, nil
	}
	known, err := commits(remote)
	if err != nil {
		return nil, err
	}
	asked = len(known) < len(local)
	tips, err := commits(local)
	if err != nil || len(tips) == 0 {
		return nil, err
	}
	found, err := scan(tips, known)
	if err != nil || len(found) == 0 || !asked {
		return found, err
	}
	// Something looks wrong, but it may already be on the server through another branch. Remote-tracking refs are
	// not proof: in a copy made before the history was rewritten they still point to the old one. Ask the server.
	out, err := git(nil, "ls-remote", "--quiet", url)
	if err != nil {
		return found, nil
	}
	var onServer []string
	for _, l := range strings.Split(string(out), "\n") {
		if f := strings.Fields(l); len(f) == 2 {
			onServer = append(onServer, f[0])
		}
	}
	if known, err = commits(onServer); err != nil {
		return nil, err
	}
	return scan(tips, known)
}

// scan looks at the commits reachable from tips and not from known.
func scan(tips, known []string) ([]finding, error) {
	var revs bytes.Buffer
	for _, t := range tips {
		fmt.Fprintln(&revs, t)
	}
	for _, k := range known {
		fmt.Fprintln(&revs, "^"+k)
	}
	var found []finding
	out, err := git(revs.Bytes(), "rev-list", "--stdin")
	if err != nil {
		return nil, err
	}
	for _, id := range strings.Fields(string(out)) {
		sum := sha256.Sum256([]byte(id))
		if replacedCommits[hex.EncodeToString(sum[:])] {
			found = append(found, finding{commit: id})
		}
	}

	// --full-history: by default git skips a side branch that added and later removed a file.
	// -c: of a merge, only what is in none of its parents.
	args := append([]string{"-c", "core.quotePath=false", "log", "--stdin", "--full-history", "-c", "--raw", "--no-abbrev",
		"--no-renames", "--format=commit %H", "--"}, credentialPaths...)
	if out, err = git(revs.Bytes(), args...); err != nil {
		return nil, err
	}
	var candidates []finding
	var blobs []string
	commit := ""
	for _, l := range strings.Split(string(out), "\n") {
		if id, ok := strings.CutPrefix(l, "commit "); ok {
			commit = id
			continue
		}
		meta, file, ok := strings.Cut(l, "\t")
		if !ok || !strings.HasPrefix(meta, ":") {
			continue
		}
		parents := len(meta) - len(strings.TrimLeft(meta, ":"))
		fields := strings.Fields(strings.TrimLeft(meta, ":")) // parents+1 modes, parents+1 ids, status
		if len(fields) < 2*parents+2 || isZero(fields[2*parents+1]) || fields[parents] == "160000" {
			continue
		}
		candidates = append(candidates, finding{commit, file})
		blobs = append(blobs, fields[2*parents+1])
	}
	secret, err := dockerCredentials(candidates, blobs)
	if err != nil {
		return nil, err
	}
	for i, f := range candidates {
		if secret[blobs[i]] || !strings.HasSuffix(f.path, "config.json") || inCredentialsDir(f.path) {
			found = append(found, f)
		}
	}
	return found, nil
}

func inCredentialsDir(file string) bool {
	for dir := path.Dir(file); dir != "."; dir = path.Dir(dir) {
		if base := path.Base(dir); base == ".kaxf" || base == ".promote" {
			return true
		}
	}
	return false
}

// dockerCredentials tells which blobs are a Docker client configuration with credentials in it.
func dockerCredentials(candidates []finding, blobs []string) (map[string]bool, error) {
	secret := map[string]bool{}
	if len(candidates) == 0 {
		return secret, nil
	}
	out, err := git([]byte(strings.Join(blobs, "\n")+"\n"), "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	r := bufio.NewReader(bytes.NewReader(out))
	for range blobs {
		var id, kind string
		var size int
		header, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		if _, err := fmt.Sscan(header, &id, &kind, &size); err != nil {
			return nil, fmt.Errorf("git cat-file: %q", strings.TrimSpace(header))
		}
		data := make([]byte, size+1) // and the newline after it
		if _, err := io.ReadFull(r, data); err != nil {
			return nil, err
		}
		var config struct {
			Auths map[string]struct{ Auth, Password, IdentityToken, RegistryToken string }
		}
		if json.Unmarshal(data, &config) != nil {
			continue
		}
		for _, a := range config.Auths {
			if a.Auth != "" || a.Password != "" || a.IdentityToken != "" || a.RegistryToken != "" {
				secret[id] = true
			}
		}
	}
	return secret, nil
}

// commits resolves ids to the commits this repository has; the others, and tags of files, are left out.
func commits(ids []string) ([]string, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	out, err := git([]byte(strings.Join(ids, "^{commit}\n")+"^{commit}\n"), "cat-file", "--batch-check=%(objectname) %(objecttype)")
	if err != nil {
		return nil, err
	}
	var found []string
	for _, l := range strings.Split(string(out), "\n") {
		if id, ok := strings.CutSuffix(l, " commit"); ok {
			found = append(found, id)
		}
	}
	return found, nil
}

func isZero(id string) bool { return strings.Trim(id, "0") == "" }

// git runs in the folder and with the environment git gave to the hook.
func git(stdin []byte, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return nil, fmt.Errorf("git %s: %s", args[0], strings.TrimSpace(string(exit.Stderr)))
	}
	return out, err
}

func choose(getenv func(string) string, pt, en string) string {
	for _, key := range []string{"KXF_LANG", "LC_ALL", "LANG"} {
		if language := getenv(key); language != "" {
			if strings.HasPrefix(strings.ToLower(language), "pt") {
				return pt
			}
			return en
		}
	}
	return pt
}
