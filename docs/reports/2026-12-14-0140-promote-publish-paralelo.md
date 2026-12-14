# `kxf promote publish next`: publicação e promoção em paralelo, VERSION sempre no Git

## Alterações (`cli/internal/promote`)
- `parallel.go`: `paced()` (sem autenticação ou `PROMOTE_API_THROTTLE=1` mantém o ritmo antigo), `registryJobs()`
  (`PROMOTE_PUSH_JOBS`, 3 por omissão) e `eachService()` (saída prefixada por serviço).
- `publish.go`: o passo 2 de `publish next` publica os serviços em paralelo (`publishService`); `latest` passa a ser um
  alias de registo (`imagetools create`) da imagem versionada, com `docker push` como recurso; `docker push --quiet`.
- `execute.go` / `plan.go`: verificação das imagens de origem e aliases da promoção em paralelo; o relatório mantém a
  ordem do plano; sem a espera de 15 s entre stages quando autenticado.
- `dockerops.go`: `CheckDockerAuth` pergunta uma vez por execução; `Throttle` e `authDelay` só atuam em modo pausado;
  as duas tags Git de um submódulo seguem num único `git push --force <remoto> refs/tags/…` em vez de `--tags` por tag.
- Git: o commit e o push do `VERSION` voltam a acontecer sempre (com a verificação prévia do upstream); `--with-git`
  passa a decidir só as tags Git da release; `--no-git` continua aceite e equivale à omissão.
- Ajuda (`help_texts.go` e `bin/src/promote-help.sh`) e `bin/SoT/promote.md` atualizados.

## Medição (FlowCore, 6 serviços, conta autenticada)
Plano da promoção `main → prod`: 18,5 s → 6,6 s. A publicação e a promoção reais não foram executadas (enviariam uma
versão nova para o Docker Hub); a estimativa pelo código é de ~3 min para menos de 1 min nesses dois passos.

## Validações
`go vet` e `go test -race ./...` no módulo `cli` passam.

## Por fazer
- Instalar o binário (`make bin-install-cli`) — não foi instalado, há outra sessão com alterações em curso no CLI.
- Os scripts Bash antigos em `bin/src` só tiveram a ajuda atualizada; a lógica vive no CLI Go.
- `VERSION` do KaxaFirme não foi incrementado por esta sessão.
- `promote plan` não chama `EnsureDockerContext`: com um contexto Docker inacessível é tratado como não autenticado.
