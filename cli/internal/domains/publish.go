package domains

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
)

type templateAnswer struct {
	Found        bool     `json:"found"`
	Errors       []string `json:"errors"`
	Publications []struct {
		// The declaration goes back to the API as it came: this command only chooses the domains.
		Input            map[string]json.RawMessage `json:"input"`
		Zones            *[]string                  `json:"zones"`
		Container        string                     `json:"container"`
		Problems         []string                   `json:"problems"`
		SuggestedDomains []string                   `json:"suggestedDomains"`
	} `json:"publications"`
}

type job struct {
	container string
	name      string
	domains   []string
	ssl       string
	body      any
}

func (s *session) publishTemplate() error {
	stack, err := s.ensureStack()
	if err != nil {
		return err
	}
	var template templateAnswer
	if err := s.call("GET", "/domain-publications/"+s.serverID+"/stack/"+url.PathEscape(stack)+"/template", nil, &template); err != nil {
		return err
	}
	if !template.Found {
		return errors.New(s.t("o projeto não tem publish.template; use --auto [<domínio base>] ou indique <serviço> <domínio>", "the project has no publish.template; use --auto [<base domain>] or give <service> <domain>"))
	}
	existing, err := s.publications()
	if err != nil {
		return err
	}
	failed := len(template.Errors) > 0
	for _, message := range template.Errors {
		s.say("✗ %s", serverMessage(message, s.t))
	}
	unknown := map[string]bool{}
	for _, name := range append(slices.Collect(maps.Keys(s.chosen)), s.only...) {
		unknown[name] = true
	}
	var jobs []job
	for _, p := range template.Publications {
		var name, ssl string
		var domains []string
		_ = json.Unmarshal(p.Input["name"], &name)
		_ = json.Unmarshal(p.Input["ssl"], &ssl)
		_ = json.Unmarshal(p.Input["domains"], &domains)
		delete(unknown, name)
		if len(s.only) > 0 && !slices.Contains(s.only, name) {
			continue
		}
		if i := slices.IndexFunc(existing, func(e publication) bool { return e.Name == name }); i >= 0 {
			failed = !s.report(existing[i]) || failed
			if _, asked := s.chosen[name]; asked && !slices.Equal(existing[i].Domains, s.chosen[name]) {
				s.say("  %s", s.t("já existe com outros domínios; remova-a primeiro para os mudar", "it already exists on other domains; remove it first to change them"))
				failed = true
			}
			continue
		}
		if len(p.Problems) > 0 || p.Container == "" {
			failed = true
			for _, problem := range p.Problems {
				s.say("✗ %s: %s", name, serverMessage(problem, s.t))
			}
			continue
		}
		if len(domains) == 0 {
			domains = p.SuggestedDomains
		}
		if chosen, ok := s.chosen[name]; ok {
			domains = chosen
		} else if !s.yes && !s.dryRun {
			if domains, err = s.askDomains(name, domains); err != nil {
				return err
			}
			if domains == nil {
				continue
			}
		}
		if len(domains) == 0 {
			s.say("✗ %s: %s", name, s.t("sem domínio sugerido; indique --domain "+name+"=<domínio>", "no suggested domain; give --domain "+name+"=<domain>"))
			failed = true
			continue
		}
		body := maps.Clone(p.Input)
		body["domains"], _ = json.Marshal(domains)
		body["stackId"], _ = json.Marshal(stack)
		if p.Zones != nil {
			body["zones"], _ = json.Marshal(*p.Zones)
		}
		jobs = append(jobs, job{p.Container, name, domains, ssl, body})
	}
	if len(unknown) > 0 {
		return errors.New(s.t("o publish.template não declara: ", "the publish.template does not declare: ") + strings.Join(slices.Sorted(maps.Keys(unknown)), ", "))
	}
	if err := s.publish(jobs); err != nil {
		return err
	}
	if failed {
		return errFailed
	}
	return nil
}

// askDomains returns nil domains when the publication is to be left out.
func (s *session) askDomains(name string, suggested []string) ([]string, error) {
	for {
		answer, ok := s.ask(fmt.Sprintf(s.t("Domínio de %s («-» para saltar)", "Domain of %s (\"-\" to skip)"), name), strings.Join(suggested, " "))
		if !ok {
			return nil, errCancelled
		}
		if answer == "-" {
			return nil, nil
		}
		domains, err := parseDomains(answer, s.t)
		if err == nil && len(domains) > 0 {
			return domains, nil
		}
		if err != nil {
			s.say("%s", err)
		}
	}
}

// publish shows the jobs, asks once, starts them one by one and waits for all.
func (s *session) publish(jobs []job) error {
	if len(jobs) == 0 {
		return nil
	}
	s.say(s.t("A publicar da stack %s:", "To publish from the stack %s:"), s.project())
	for _, j := range jobs {
		s.say("  %s  %s  → %s", j.name, publication{Domains: j.domains, SSL: j.ssl}.address(), j.container)
	}
	if s.dryRun {
		return nil
	}
	if !s.confirm(s.t("Publicar?", "Publish?")) {
		return errCancelled
	}
	var ids []string
	failed := false
	for _, j := range jobs {
		var created publication
		if err := s.call("POST", "/domain-publications/"+s.serverID+"/"+url.PathEscape(j.container), j.body, &created); err != nil {
			s.say("✗ %s: %s", j.name, err)
			failed = true
			continue
		}
		ids = append(ids, created.ID)
	}
	if err := s.follow(ids); err != nil {
		return err
	}
	if failed {
		return errFailed
	}
	return nil
}

func (s *session) publishAuto() error {
	stack, err := s.ensureStack()
	if err != nil {
		return err
	}
	path := "/domain-publications/" + s.serverID + "/stack/" + url.PathEscape(stack) + "/auto-publish"
	type plan struct {
		BaseDomain string
		Items      []struct {
			Name, Container string
			Domains         []string
			Skip            string
		}
	}
	preview := func(base string) (p plan, err error) {
		body := map[string]any{}
		if base != "" {
			body["baseDomain"] = base
		}
		return p, s.call("POST", path+"/preview", body, &p)
	}
	p, err := preview(s.base)
	if err != nil {
		return err
	}
	if s.base == "" && !s.yes && !s.dryRun {
		answer, ok := s.ask(s.t("Domínio base", "Base domain"), p.BaseDomain)
		if !ok {
			return errCancelled
		}
		chosen, err := parseDomains(answer, s.t)
		if err != nil {
			return err
		}
		if len(chosen) == 1 && chosen[0] != p.BaseDomain {
			if p, err = preview(chosen[0]); err != nil {
				return err
			}
		}
	}
	if p.BaseDomain == "" {
		return errors.New(s.t("o KaxaFirme não tem um domínio base a sugerir; indique-o: --auto <domínio base>", "KaxaFirme has no base domain to suggest; give one: --auto <base domain>"))
	}
	if len(p.Items) == 0 {
		return errors.New(s.t("nada a publicar: o projeto não tem publish.template nem serviços com a etiqueta kxf.publish.port", "nothing to publish: the project has neither a publish.template nor services labelled kxf.publish.port"))
	}
	pending, failed := 0, false
	for _, item := range p.Items {
		switch item.Skip {
		case "":
			pending++
			s.say("  %s  https://%s  → %s", item.Name, strings.Join(item.Domains, " https://"), item.Container)
		case "exists":
			s.say("= %s  %s", item.Name, s.t("já publicado", "already published"))
		default:
			failed = true
			s.say("✗ %s  %s", item.Name, s.t("nenhum container da stack tem o alias e a porta declarados", "no container of the stack has the declared alias and port"))
		}
	}
	done := func(err error) error {
		if err == nil && failed {
			return errFailed
		}
		return err
	}
	if pending == 0 || s.dryRun {
		return done(nil)
	}
	if !s.confirm(fmt.Sprintf(s.t("Publicar em %s?", "Publish under %s?"), p.BaseDomain)) {
		return errCancelled
	}
	var result struct {
		Published []string
		Failed    []struct{ Name, Error string }
	}
	if err := s.call("POST", path, map[string]any{"baseDomain": p.BaseDomain, "sharedCertificate": !s.ownCertificates}, &result); err != nil {
		return err
	}
	for _, item := range result.Failed {
		failed = true
		s.say("✗ %s: %s", item.Name, serverMessage(item.Error, s.t))
	}
	all, err := s.publications()
	if err != nil {
		return err
	}
	var ids []string
	for _, record := range all {
		if slices.Contains(result.Published, record.Name) {
			ids = append(ids, record.ID)
		}
	}
	return done(s.follow(ids))
}

func (s *session) publishDirect() error {
	i := slices.IndexFunc(s.services, func(c service) bool { return c.name == s.service || c.container == s.service })
	if i < 0 {
		var names []string
		for _, c := range s.services {
			if !slices.Contains(names, c.name) {
				names = append(names, c.name)
			}
		}
		slices.Sort(names)
		return errors.New(s.t("a stack não tem o serviço ", "the stack does not have the service ") + s.service + " (" + strings.Join(names, ", ") + ")")
	}
	container := s.services[i].container
	var target struct {
		Aliases []string
		Ports   []int
	}
	if err := s.call("GET", "/resources/containers/"+s.serverID+"/"+url.PathEscape(container)+"/publication-target", nil, &target); err != nil {
		return err
	}
	port := s.port
	if port == 0 && len(target.Ports) == 1 {
		port = target.Ports[0]
	}
	if !slices.Contains(target.Ports, port) {
		return errors.New(s.t("indique uma porta exposta pelo serviço: ", "give a port exposed by the service: ") + strings.Trim(fmt.Sprint(target.Ports), "[]"))
	}
	if len(target.Aliases) == 0 {
		return errors.New(s.t("o container não tem um nome válido na rede wnet", "the container has no valid name on the wnet network"))
	}
	// The name the project gave it on wnet, else the container's: the service name alone may be another stack's too.
	alias := target.Aliases[0]
	if j := slices.IndexFunc(target.Aliases, func(a string) bool { return strings.HasSuffix(a, ".wnet") }); j >= 0 {
		alias = target.Aliases[j]
	}
	name, ssl := s.name, "bindnet"
	if name == "" {
		name = s.domains[0]
	}
	if s.noSSL {
		ssl = "none"
	}
	nginx := map[string]any{"clientMaxBodySize": 100, "connectTimeout": 10, "readTimeout": 3600, "sendTimeout": 3600, "websocket": true, "directives": ""}
	if s.health != "" {
		nginx["health"] = map[string]any{"path": s.health, "method": "GET", "expect": []string{"2xx"}, "timeout": 8}
	}
	return s.publish([]job{{container, name, s.domains, ssl, map[string]any{
		"name": name, "domains": s.domains, "alias": alias, "port": port, "ssl": ssl, "forceHttps": ssl != "none", "nginxOptions": nginx,
	}}})
}
