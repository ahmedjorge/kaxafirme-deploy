# CI/CD de stacks pelo agente do servidor

Estado: implementado em 2026-12-07 (agente v2 2.5.0).

O CI/CD é feito pelo **agente v2 do servidor**, não pelo KaxaFirme: o agente guarda as
pipelines na sua base SQLite, segue o repositório ou as imagens e executa o redeploy por
conta própria. Funciona mesmo quando nenhum KaxaFirme está aberto (o KaxaFirme passa a
ser uma aplicação local; ver [agent-v2.md](agent-v2.md)).

## Que stacks suportam

| Stack | Suporta | O que o agente segue |
| --- | --- | --- |
| Git gerida pelo KaxaFirme (incluindo clones do Portainer) | Sim | Commit da branch configurada |
| Compose gerida pelo KaxaFirme | Sim | Digest das imagens no registry |
| Descoberta no servidor (não gerida) | Não | — converta-a primeiro |
| Adotada do Portainer (deploy na pasta do Portainer) | Ainda não | — |
| Servidor local do KaxaFirme | Não | — exige agente v2 num servidor remoto |

O separador **CI/CD** dos detalhes da stack explica o motivo quando a stack não é elegível.
Só utilizadores com `stacks.manage` veem e configuram o CI/CD (a resposta inclui o segredo do webhook).

## Como funciona

1. **Ativar** (`PUT /api/stacks/:id/cicd`): o backend gera o mesmo script do botão
   "Git pull + puxar imagens" (ou "Puxar imagens + redeploy" em stacks Compose) e escreve-o no
   servidor, por SSH, em `~/.kaxafirme/stacks/<stackId>/cicd/deploy.sh` e as variáveis em
   `deploy.env` (modo 0600). Regista a pipeline no agente com o SHA-256 dos dois ficheiros,
   a branch, a conta Git (cifrada pelo agente com `/data/cicd.key`, AES-GCM) e o intervalo de
   verificação. O commit que já está no servidor é a base: só o que vier depois é aplicado.
2. **Disparo** — um de três:
   - *Verificação automática* (1 min a 7 dias, ou desligada): Git por smart HTTP
     (`info/refs`, como `git ls-remote`, sem clone); imagens pelo digest do registry através
     do Docker (`/distribution`). Repositórios SSH só funcionam com webhook.
   - *Webhook* público `POST /api/cicd/hooks/:stackId`: o backend reencaminha o corpo exato e
     os cabeçalhos de assinatura pelo túnel SSH; o **agente** valida o segredo. Aceita GitHub,
     Gitea e Forgejo (`X-Hub-Signature-256`/`X-Gitea-Signature`, HMAC-SHA256 do corpo),
     GitLab (`X-Gitlab-Token`) e qualquer CI com `X-Kaxafirme-Token`, `Authorization: Bearer`
     ou `?token=`. Pushes para outras branches, `ping` e eliminação de branch não fazem deploy.
     Dez falhas de segredo num minuto bloqueiam o webhook dessa stack por 5 minutos.
   - *Manual*: botões **Deploy agora** e **Verificar agora**.
3. **Execução**: o agente confirma o SHA-256 dos ficheiros (nada fora do que o KaxaFirme
   escreveu é executado), cria o container `kaxafirme-cicd-<stackId>` a partir da imagem
   `kaxafirme-cicd-runner:1` (`docker:27-cli` + git + Node.js, construída no servidor na
   primeira execução), monta apenas a pasta de trabalho da stack e o socket Docker, corre o
   script e devolve a pasta ao dono original. Execuções da mesma stack nunca se sobrepõem:
   disparos durante uma execução ficam em fila e os mais recentes substituem os antigos.
   O watcher de segurança do agente confia neste container porque foi o próprio agente a
   criá-lo (a label sozinha não basta).
4. **Histórico**: as últimas 50 execuções por stack, com o fim do registo (32 KiB).
   Uma alteração que falhou na verificação automática não é repetida até haver nova
   alteração, um disparo manual/webhook ou novas definições.

Quando a stack é editada, muda de branch ou é atualizada pelo KaxaFirme, o backend volta a
materializar o script e atualiza a pipeline. Se os ficheiros forem alterados por outra via,
o agente recusa executar até as definições de CI/CD serem guardadas de novo. Eliminar a
stack remove a pipeline; **Desativar CI/CD** remove também os ficheiros do servidor.

## Configurar o webhook

O URL mostrado no separador usa a origem do browser; defina `CICD_PUBLIC_URL` no backend
quando o KaxaFirme é acedido por outro endereço público. O webhook só funciona enquanto um
KaxaFirme acessível pela Internet estiver ligado ao servidor; a verificação automática não
depende disso.

- **GitHub**: *Settings → Webhooks*, Content type `application/json`, Secret = segredo, evento *push*.
- **GitLab**: *Settings → Webhooks*, Secret token = segredo, *Push events*.
- **Gitea/Forgejo**: Webhook Gitea, Secret = segredo, evento *push*.
- **Outro CI** (por exemplo depois de publicar uma imagem):

```bash
curl -fsS -X POST -H "X-Kaxafirme-Token: $KAXAFIRME_CICD_SECRET" https://kaxafirme.example.com/api/cicd/hooks/<stackId>
```

## API do agente (`/v2/cicd`, com o token do agente)

| Método e caminho | Descrição |
| --- | --- |
| `GET /pipelines` · `GET/PUT/DELETE /pipelines/{id}` | Pipelines (o detalhe inclui o segredo do webhook). |
| `POST /pipelines/{id}/secret` | Gera um novo segredo. |
| `POST /pipelines/{id}/run` · `POST /pipelines/{id}/check` | Deploy manual · verificação imediata. |
| `POST /pipelines/{id}/hook` | Webhook reencaminhado (verificado com o segredo da pipeline). |
| `GET /pipelines/{id}/runs` · `GET /runs/{run}` | Execuções · detalhe com o registo. |

## Limitações conhecidas

- Registries privados que não sejam a conta Docker Hub da stack não estão disponíveis no
  runner (usa `/root/.docker` vazio) nem na comparação de digests.
- O corpo dos webhooks está limitado pelo parser JSON do backend (100 KiB por omissão);
  pushes muito grandes podem ser recusados com 413.
- O redeploy feito pelo agente e uma operação iniciada no KaxaFirme na mesma stack não se
  bloqueiam mutuamente; evite operar a stack enquanto uma execução de CI/CD está a correr.
