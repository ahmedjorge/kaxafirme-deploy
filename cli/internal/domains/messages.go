package domains

import "strings"

// text picks the Portuguese or the English version of a message.
type text func(pt, en string) string

func language(getenv func(string) string) text {
	value := ""
	for _, key := range []string{"KXF_LANG", "LC_ALL", "LANG"} {
		if value = getenv(key); value != "" {
			break
		}
	}
	english := value != "" && !strings.HasPrefix(strings.ToLower(value), "pt")
	return func(pt, en string) string {
		if english {
			return en
		}
		return pt
	}
}

// The API answers in Portuguese and the web interface translates it; these are the answers this command can get.
var serverMessages = map[string]string{
	"Nenhum container da stack tem este alias e porta na wnet (a stack está implantada?).":   "No container of the stack has this alias and port on wnet (is the stack running?).",
	"Já existe uma publicação com este nome neste servidor.":                                 "There is already a publication with this name on this server.",
	"Já existe em sites-available um site com este nome; escolha outro nome.":                "sites-available already has a site with this name; choose another one.",
	"Um dos domínios já pertence a outra publicação neste servidor.":                         "One of the domains already belongs to another publication on this server.",
	"Um dos domínios já é servido por outro site do nginx. Veja a página Domínios.":          "One of the domains is already served by another nginx site. See the Domains page.",
	"O Bindnet só aceita rotas para o serviço da publicação, sem diretivas livres do nginx.": "Bindnet only accepts routes to the publication's own service, without free nginx directives.",
	"Configure a integração Bindnet ou inicie o Bindnet neste computador.":                   "Set up the Bindnet integration or start Bindnet on this computer.",
	"O container deve estar ligado à rede wnet.":                                             "The container must be connected to the wnet network.",
	"O container não expõe nenhuma porta TCP.":                                               "The container exposes no TCP port.",
	"O container não tem um alias DNS válido na rede wnet.":                                  "The container has no valid DNS alias on the wnet network.",
	"Escolha um alias da wnet e uma porta TCP exposta pelo container.":                       "Choose a wnet alias and a TCP port exposed by the container.",
	"Domínio inválido ou repetido.":                                                          "Invalid or repeated domain.",
	"Só pode retomar uma publicação que falhou.":                                             "Only a failed publication can be retried.",
	"Publicação interrompida ou expirada. Verifique o site na página Domínios e retome.":     "Publication interrupted or expired. Check the site on the Domains page and retry.",
	"Não foi possível ler o publish.template do projeto:":                                    "The project's publish.template could not be read:",
	"Variáveis sem valor:": "Variables without a value:",
	"YAML inválido:":       "Invalid YAML:",
}

// serverMessage translates an exact message, or the fixed start of one that ends in a detail.
func serverMessage(message string, t text) string {
	if english, ok := serverMessages[message]; ok {
		return t(message, english)
	}
	for start, english := range serverMessages {
		if strings.HasSuffix(start, ":") && strings.HasPrefix(message, start) {
			return t(message, english+strings.TrimPrefix(message, start))
		}
	}
	return message
}

const helpPT = `Publicar os domínios de uma stack deste computador, pelo KaxaFirme local.

Uso (na pasta do projeto, com a stack a correr):
kxf domains [list]                                  publicações desta stack
kxf domains publish                                 as do publish.template do projeto, com os domínios sugeridos
kxf domains publish --auto [<domínio base>]         todos os serviços declarados, em <nome>.<domínio base>
kxf domains publish <serviço>[:<porta>] <domínio>…  um serviço, diretamente
kxf domains retry <nome|domínio>                    retomar uma publicação que falhou
kxf domains remove <nome|domínio>…                  deixar de publicar

Opções:
  --domain <publicação>=<domínio>[,…]  domínio de uma publicação do template (pode repetir)
  --only <publicação>[,…]              publicar só estas do template
  --name <nome>                        nome da publicação direta (por omissão, o domínio)
  --health <caminho>                   rota de verificação da publicação direta
  --no-ssl                             publicação direta só em HTTP
  --own-certificates                   com --auto, um certificado por publicação em vez de um partilhado
  --dry-run                            mostrar o que seria publicado, sem publicar
  -y, --yes                            aceitar os domínios sugeridos e não pedir confirmação
  --dir <pasta>                        pasta do projeto (por omissão, a atual)
  --stack <nome>                       projeto Compose, se a pasta tiver vários
  --kxf <container>                    backend do KaxaFirme, se houver vários a correr

O certificado é o do Bindnet. Uma stack que o KaxaFirme ainda não conheça é acrescentada à sua lista.
Termina com 0 se tudo ficou publicado, 1 se algo falhou e 2 se o comando estiver errado.
`

const helpEN = `Publish the domains of a stack of this computer, through the local KaxaFirme.

Usage (in the project folder, with the stack running):
kxf domains [list]                                  publications of this stack
kxf domains publish                                 those of the project's publish.template, on the suggested domains
kxf domains publish --auto [<base domain>]          every declared service, on <name>.<base domain>
kxf domains publish <service>[:<port>] <domain>...  one service, directly
kxf domains retry <name|domain>                     retry a publication that failed
kxf domains remove <name|domain>...                 stop publishing

Options:
  --domain <publication>=<domain>[,...]  domain of a publication of the template (can be repeated)
  --only <publication>[,...]             publish only these of the template
  --name <name>                          name of the direct publication (default: the domain)
  --health <path>                        route that checks the direct publication
  --no-ssl                               direct publication over HTTP only
  --own-certificates                     with --auto, one certificate per publication instead of a shared one
  --dry-run                              show what would be published, without publishing
  -y, --yes                              accept the suggested domains and do not ask
  --dir <folder>                         project folder (default: the current one)
  --stack <name>                         Compose project, when the folder has several
  --kxf <container>                      KaxaFirme backend, when several are running

The certificate is Bindnet's. A stack KaxaFirme does not know yet is added to its list.
Exits with 0 when everything is published, 1 when something failed and 2 when the command is wrong.
`
