// Package domains is `kxf domains`: publishes the domains of a Compose stack of this computer through the local
// KaxaFirme (KXF), from the project's publish.template, automatically under a base domain, or one service directly.
// The rules (template, Bindnet, certificates, conflicts) are those of the KaxaFirme API; nothing is decided here.
package domains

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

type options struct {
	action, dir, stack, kxf string
	auto                    bool
	base                    string
	service                 string
	port                    int
	domains                 []string
	targets                 []string // retry, remove
	chosen                  map[string][]string
	only                    []string
	name, health            string
	noSSL, ownCertificates  bool
	dryRun, yes             bool
}

var domainPattern = regexp.MustCompile(`^(?:[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)

// parseDomains accepts names separated by commas or spaces, and pasted addresses.
func parseDomains(value string, t text) (out []string, err error) {
	for _, item := range strings.FieldsFunc(value, func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
		name := strings.ToLower(item)
		if _, rest, found := strings.Cut(name, "://"); found {
			name = rest
		}
		name = strings.TrimSuffix(name, "/")
		if len(name) > 253 || !domainPattern.MatchString(name) {
			return nil, errors.New(t("domínio inválido: ", "invalid domain: ") + item)
		}
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out, nil
}

func parseArgs(args []string, t text) (options, error) {
	o := options{action: "list", chosen: map[string][]string{}}
	var words []string
	mode := map[string]string{} // options that belong to one way of publishing
	for i := 0; i < len(args); i++ {
		name, value, inline := strings.Cut(args[i], "=")
		take := func() (string, error) {
			if !inline {
				if i++; i == len(args) {
					return "", errors.New(t("falta o valor de ", "missing value for ") + name)
				}
				value = args[i]
			}
			if value == "" {
				return "", errors.New(t("falta o valor de ", "missing value for ") + name)
			}
			return value, nil
		}
		var err error
		switch name {
		case "--dir":
			o.dir, err = take()
		case "--stack":
			o.stack, err = take()
		case "--kxf":
			o.kxf, err = take()
		case "--name":
			mode[name] = "direct"
			o.name, err = take()
		case "--health":
			mode[name] = "direct"
			if o.health, err = take(); err == nil && !strings.HasPrefix(o.health, "/") {
				err = errors.New(t("--health é um caminho, como /health", "--health is a path, such as /health"))
			}
		case "--only":
			mode[name] = "template"
			if value, err = take(); err == nil {
				o.only = append(o.only, strings.FieldsFunc(value, func(r rune) bool { return r == ',' })...)
			}
		case "--domain":
			mode[name] = "template"
			if value, err = take(); err == nil {
				publication, list, found := strings.Cut(value, "=")
				var domains []string
				if domains, err = parseDomains(list, t); err == nil && (!found || publication == "" || len(domains) == 0) {
					err = errors.New(t("use --domain <publicação>=<domínio>", "use --domain <publication>=<domain>"))
				}
				o.chosen[publication] = append(o.chosen[publication], domains...)
			}
		case "--auto", "--no-ssl", "--own-certificates", "--dry-run", "--yes", "-y":
			if inline {
				return o, errors.New(t("argumento desconhecido: ", "unknown argument: ") + args[i])
			}
			switch name {
			case "--auto":
				o.auto = true
			case "--no-ssl":
				mode[name], o.noSSL = "direct", true
			case "--own-certificates":
				mode[name], o.ownCertificates = "auto", true
			case "--dry-run":
				o.dryRun = true
			default:
				o.yes = true
			}
		default:
			if strings.HasPrefix(name, "-") {
				return o, errors.New(t("argumento desconhecido: ", "unknown argument: ") + name)
			}
			words = append(words, args[i])
		}
		if err != nil {
			return o, err
		}
	}
	if len(words) > 0 {
		o.action, words = words[0], words[1:]
	}
	kind := ""
	switch o.action {
	case "list", "ls":
		o.action = "list"
		if len(words) > 0 {
			return o, errors.New(t("argumento desconhecido: ", "unknown argument: ") + words[0])
		}
	case "retry", "remove", "rm":
		if o.action == "rm" {
			o.action = "remove"
		}
		if len(words) == 0 || (o.action == "retry" && len(words) > 1) {
			return o, errors.New(t("indique o nome ou o domínio da publicação", "give the name or the domain of the publication"))
		}
		o.targets = words
	case "publish":
		switch {
		case o.auto:
			kind = "auto"
			if len(words) > 1 {
				return o, errors.New(t("--auto aceita um só domínio base", "--auto takes a single base domain"))
			}
			if len(words) == 1 {
				list, err := parseDomains(words[0], t)
				if err != nil {
					return o, err
				}
				if len(list) != 1 {
					return o, errors.New(t("--auto aceita um só domínio base", "--auto takes a single base domain"))
				}
				o.base = list[0]
			}
		case len(words) == 0:
			kind = "template"
		default:
			kind = "direct"
			var port string
			var found bool
			if o.service, port, found = strings.Cut(words[0], ":"); found {
				n, err := strconv.Atoi(port)
				if err != nil || n < 1 || n > 65535 {
					return o, errors.New(t("porta inválida: ", "invalid port: ") + port)
				}
				o.port = n
			}
			var err error
			if o.domains, err = parseDomains(strings.Join(words[1:], " "), t); err != nil {
				return o, err
			}
			if o.service == "" || len(o.domains) == 0 {
				return o, errors.New(t("use kxf domains publish <serviço>[:<porta>] <domínio>", "use kxf domains publish <service>[:<port>] <domain>"))
			}
		}
	default:
		return o, errors.New(t("comando desconhecido: ", "unknown command: ") + o.action)
	}
	if o.auto && kind != "auto" {
		return o, errors.New(t("--auto só se usa com publish", "--auto is only for publish"))
	}
	for name, wanted := range mode {
		if wanted != kind {
			return o, errors.New(t("esta opção não se aplica a este comando: ", "this option does not apply to this command: ") + name)
		}
	}
	return o, nil
}

type publication struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Domains   []string `json:"domains"`
	Container string   `json:"container"`
	Port      int      `json:"port"`
	SSL       string   `json:"ssl"`
	Status    string   `json:"status"`
	Error     string   `json:"error"`
	StackID   string   `json:"stackId"`
}

func (p publication) address() string {
	scheme := "https://"
	if p.SSL == "none" {
		scheme = "http://"
	}
	return scheme + strings.Join(p.Domains, " "+scheme)
}

type session struct {
	api
	options
	t        text
	in       *bufio.Reader
	out      io.Writer
	services []service
	serverID string
	interval time.Duration
	patience time.Duration
}

func (s *session) say(format string, args ...any) { fmt.Fprintf(s.out, format+"\n", args...) }

// ask returns the answer, or fallback for an empty one. ok is false when nobody can answer.
func (s *session) ask(question, fallback string) (answer string, ok bool) {
	if fallback != "" {
		question += " [" + fallback + "]"
	}
	fmt.Fprint(s.out, question+": ")
	line, err := s.in.ReadString('\n')
	line = strings.TrimSpace(line)
	if err != nil && line == "" {
		fmt.Fprintln(s.out)
		return "", false
	}
	if line == "" {
		line = fallback
	}
	return line, true
}

func (s *session) confirm(question string) bool {
	if s.yes {
		return true
	}
	answer, ok := s.ask(question+s.t(" [S/n]", " [Y/n]"), "")
	answer = strings.ToLower(answer)
	return ok && (answer == "" || answer == "s" || answer == "sim" || answer == "y" || answer == "yes")
}

func (s *session) project() string { return s.services[0].project }

func (s *session) findServer() error {
	var servers []struct{ ID, Host string }
	if err := s.call("GET", "/servers", nil, &servers); err != nil {
		return err
	}
	for _, server := range servers {
		if strings.EqualFold(strings.TrimSpace(server.Host), "local") {
			s.serverID = server.ID
			return nil
		}
	}
	return errors.New(s.t("o KaxaFirme não tem o servidor Local configurado", "KaxaFirme has no Local server"))
}

func (s *session) stackID() (string, error) {
	var stacks []struct{ ID, Name, ServerID string }
	if err := s.call("GET", "/stacks", nil, &stacks); err != nil {
		return "", err
	}
	for _, stack := range stacks {
		if stack.ServerID == s.serverID && (stack.Name == s.project() || runtimeProject(stack.Name) == runtimeProject(s.project())) {
			return stack.ID, nil
		}
	}
	return "", nil
}

// ensureStack adds the stack to KaxaFirme's list when it is not there: its containers are not touched.
func (s *session) ensureStack() (string, error) {
	id, err := s.stackID()
	if err != nil || id != "" {
		return id, err
	}
	question := fmt.Sprintf(s.t("A stack %s ainda não está no KaxaFirme. Acrescentá-la (os containers não são alterados)?", "The stack %s is not in KaxaFirme yet. Add it (its containers are not changed)?"), s.project())
	if s.dryRun {
		return "", errors.New(s.t("a stack ainda não está no KaxaFirme e --dry-run não a acrescenta; repita sem --dry-run", "the stack is not in KaxaFirme yet and --dry-run does not add it; run again without --dry-run"))
	}
	if !s.confirm(question) {
		return "", errCancelled
	}
	var created struct{ ID string }
	err = s.call("POST", "/stacks", map[string]any{"name": s.project(), "serverId": s.serverID, "source": "manual", "status": "stopped", "containers": []string{}, "volumes": []string{}}, &created)
	return created.ID, err
}

// publications returns those of this stack: of one of its containers, or made from its template.
func (s *session) publications() ([]publication, error) {
	var all []publication
	if err := s.call("GET", "/domain-publications/"+s.serverID, nil, &all); err != nil {
		return nil, err
	}
	id, err := s.stackID()
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(all, func(p publication) bool {
		return !(id != "" && p.StackID == id) && !slices.ContainsFunc(s.services, func(c service) bool { return c.container == p.Container })
	}), nil
}

var (
	errCancelled = errors.New("cancelled")
	errFailed    = errors.New("failed") // already explained on the screen
)

func (s *session) list() error {
	found, err := s.publications()
	if err != nil {
		return err
	}
	if len(found) == 0 {
		s.say(s.t("A stack %s não tem domínios publicados.", "The stack %s has no published domains."), s.project())
		return nil
	}
	slices.SortFunc(found, func(a, b publication) int { return strings.Compare(a.Name, b.Name) })
	for _, p := range found {
		s.report(p)
	}
	return nil
}

func (s *session) report(p publication) (published bool) {
	switch p.Status {
	case "published":
		s.say("✓ %s  %s  → %s:%d", p.Name, p.address(), p.Container, p.Port)
		return true
	case "pending":
		s.say("… %s  %s  %s", p.Name, p.address(), s.t("(em curso)", "(in progress)"))
	default:
		s.say("✗ %s  %s  %s", p.Name, p.address(), serverMessage(p.Error, s.t))
	}
	return false
}

// follow waits for the publications to end and reports each one.
func (s *session) follow(ids []string) error {
	if len(ids) == 0 {
		return nil
	}
	deadline := time.Now().Add(s.patience)
	for {
		var all []publication
		if err := s.call("GET", "/domain-publications/"+s.serverID, nil, &all); err != nil {
			return err
		}
		mine := slices.DeleteFunc(all, func(p publication) bool { return !slices.Contains(ids, p.ID) })
		pending := slices.ContainsFunc(mine, func(p publication) bool { return p.Status == "pending" })
		if pending && time.Now().Before(deadline) {
			time.Sleep(s.interval)
			continue
		}
		failed := len(mine) != len(ids)
		for _, p := range mine {
			failed = !s.report(p) || failed
		}
		if pending {
			s.say(s.t("Ainda a publicar; veja o resultado com «kxf domains».", "Still publishing; see the result with \"kxf domains\"."))
		}
		if failed {
			return errFailed
		}
		return nil
	}
}

func (s *session) find(target string) (publication, error) {
	all, err := s.publications()
	if err != nil {
		return publication{}, err
	}
	name := target
	if domains, err := parseDomains(target, s.t); err == nil && len(domains) == 1 {
		name = domains[0]
	}
	for _, p := range all {
		if p.Name == target || slices.Contains(p.Domains, name) {
			return p, nil
		}
	}
	return publication{}, errors.New(s.t("esta stack não tem a publicação ", "this stack does not have the publication ") + target)
}

func (s *session) retry() error {
	p, err := s.find(s.targets[0])
	if err != nil {
		return err
	}
	if s.dryRun {
		s.report(p)
		return nil
	}
	if err := s.call("POST", "/domain-publications/"+url.PathEscape(p.ID)+"/retry", nil, nil); err != nil {
		return err
	}
	return s.follow([]string{p.ID})
}

func (s *session) remove() error {
	var found []publication
	for _, target := range s.targets {
		p, err := s.find(target)
		if err != nil {
			return err
		}
		if !slices.ContainsFunc(found, func(o publication) bool { return o.ID == p.ID }) {
			found = append(found, p)
		}
	}
	for _, p := range found {
		s.report(p)
	}
	if s.dryRun {
		return nil
	}
	if !s.confirm(s.t("Deixar de publicar?", "Stop publishing?")) {
		return errCancelled
	}
	for _, p := range found {
		if err := s.call("DELETE", "/domain-publications/"+url.PathEscape(p.ID), nil, nil); err != nil {
			return fmt.Errorf("%s: %w", p.Name, err)
		}
		s.say(s.t("Removida: %s", "Removed: %s"), p.Name)
	}
	return nil
}

func (s *session) execute() error {
	if err := s.findServer(); err != nil {
		return err
	}
	switch {
	case s.action == "list":
		return s.list()
	case s.action == "retry":
		return s.retry()
	case s.action == "remove":
		return s.remove()
	case s.auto:
		return s.publishAuto()
	case s.service != "":
		return s.publishDirect()
	}
	return s.publishTemplate()
}

// Run implements `kxf domains`.
func Run(args []string, getenv func(string) string, stdin io.Reader, stdout, stderr io.Writer) int {
	t := language(getenv)
	if slices.Contains(args, "--help") || slices.Contains(args, "-h") || (len(args) > 0 && args[0] == "help") {
		fmt.Fprint(stdout, t(helpPT, helpEN))
		return 0
	}
	fail := func(err error, code int) int {
		fmt.Fprintln(stderr, "kxf domains:", err)
		return code
	}
	o, err := parseArgs(args, t)
	if err != nil {
		return fail(err, 2)
	}
	if o.dir == "" {
		if o.dir, err = os.Getwd(); err != nil {
			return fail(err, 1)
		}
	}
	d, err := localDocker(t)
	if err != nil {
		return fail(err, 1)
	}
	lines, err := d.lines("ps", "-a", "--filter", "label=com.docker.compose.project", "--format", serviceFormat)
	if err != nil {
		return fail(errors.New(t("não foi possível aceder ao Docker deste computador", "cannot access Docker on this computer")), 1)
	}
	services, err := projectServices(parseServices(lines), o.dir, o.stack, t)
	if err != nil {
		return fail(err, 1)
	}
	backend, err := findBackend(d, o.kxf, t)
	if err != nil {
		return fail(err, 1)
	}
	b, err := openBridge(d, backend, t)
	if err != nil {
		return fail(errors.New(t("não foi possível ligar ao KaxaFirme", "could not connect to KaxaFirme")), 1)
	}
	defer b.close()
	s := &session{api: b, options: o, t: t, in: bufio.NewReader(stdin), out: stdout, services: services, interval: 1500 * time.Millisecond, patience: 5 * time.Minute}
	switch err := s.execute(); {
	case errors.Is(err, errCancelled):
		fmt.Fprintln(stdout, t("Cancelado: nada foi alterado.", "Cancelled: nothing was changed."))
		return 1
	case errors.Is(err, errFailed):
		return 1
	case err != nil:
		return fail(err, 1)
	}
	return 0
}
