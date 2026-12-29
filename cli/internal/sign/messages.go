package sign

import (
	"os"
	"strings"
)

var signingMessages = map[string]string{
	"KaxaFirme Desk found, but its secrets are not readable by this user; run as the service user or set KXF_URL and KXF_SIGN_TOKEN": "Foi encontrado o KaxaFirme Desk, mas os seus segredos não são legíveis por este utilizador; execute com o utilizador do serviço ou defina KXF_URL e KXF_SIGN_TOKEN",
	"KaxaFirme Desk found, but its secrets.env could not be read; set KXF_URL and KXF_SIGN_TOKEN":                                    "Foi encontrado o KaxaFirme Desk, mas não foi possível ler o seu secrets.env; defina KXF_URL e KXF_SIGN_TOKEN",
	"cannot register signing product %s automatically: %w":                                                                           "Não foi possível registar automaticamente o produto de assinatura %s: %w",
	"KXF_SIGN_TOKEN is required when KXF_URL or --url is set":                                                                        "Defina KXF_SIGN_TOKEN quando indicar KXF_URL ou --url",
	"Invalid KXF signing product": "Produto de assinatura KXF inválido",
	"Cannot access local Docker; set KXF_URL and KXF_SIGN_TOKEN to use another installation":                 "Não foi possível aceder ao Docker local; defina KXF_URL e KXF_SIGN_TOKEN para usar outra instalação",
	"Automatic signing requires a local Docker socket; set KXF_URL and KXF_SIGN_TOKEN for a remote instance": "A assinatura automática exige um socket Docker local; defina KXF_URL e KXF_SIGN_TOKEN para uma instância remota",
	"No running local KaxaFirme backend found; start it or set KXF_URL and KXF_SIGN_TOKEN":                   "Não foi encontrado um backend KaxaFirme local em execução; inicie-o ou defina KXF_URL e KXF_SIGN_TOKEN",
	"Multiple local KaxaFirme installations found; select one with KXF_URL and KXF_SIGN_TOKEN":               "Foram encontradas várias instalações KaxaFirme locais; escolha uma com KXF_URL e KXF_SIGN_TOKEN",
	"Cannot save the signing token in the project's environment file":                                        "Não foi possível guardar o token de assinatura no ficheiro de ambiente do projeto",
	"Local KaxaFirme signing failed; check the signing configuration and an active administrator account":    "A assinatura pelo KaxaFirme local falhou; verifique a configuração de assinatura e a existência de uma conta de administrador ativa",
	"Invalid response from the local KaxaFirme signing service":                                              "Resposta inválida do serviço de assinatura KaxaFirme local",
}

func signText(message string) string {
	language := os.Getenv("KXF_LANG")
	if language == "" {
		language = os.Getenv("LC_ALL")
	}
	if language == "" {
		language = os.Getenv("LANG")
	}
	if language == "" || strings.HasPrefix(language, "pt") {
		if translated, ok := signingMessages[message]; ok {
			return translated
		}
	}
	return message
}
