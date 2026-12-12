# Agente remoto v2 — arquitetura

Estado: em implementação (branch `feat/agent-v2`). Pedido de 2026-12-07.

## Objetivo

O KaxaFirme passa a ser uma aplicação **local**: cada pessoa instala-o no seu próprio
computador. O trabalho pesado e o estado partilhado ficam no **agente v2**, injetado em cada
servidor gerido. Vários KaxaFirme que conheçam o mesmo servidor veem a mesma configuração
e os mesmos dados, porque a fonte de verdade é o próprio servidor.

## Princípios de segurança

1. **Uma única porta, só em loopback.** O agente escuta em `127.0.0.1:7391` (rede do host)
   e recusa arrancar com um endereço que não seja de loopback. Nenhuma porta fica
   exposta à Internet: a firewall só precisa de 22/80/443.
2. **Acesso apenas por túnel SSH.** O KaxaFirme abre `ssh -N -L <socket-local>:127.0.0.1:7391`
   com a chave SSH do servidor. A autorização para entrar no servidor é a autenticação SSH.
   Do lado local, o túnel termina num socket unix privado (0600), não numa porta TCP.
3. **Token como segunda barreira.** O agente gera `/data/token` (32 bytes aleatórios, 0600)
   no primeiro arranque. O KaxaFirme lê-o por SSH (`docker exec kaxafirme-agent-v2 /agent token`)
   e envia-o em `Authorization: Bearer`. A comparação é em tempo constante e as falhas são
   limitadas por janela (rate limit).
4. **Sem shell arbitrária.** A API só expõe operações com nome e argumentos validados
   (allowlist herdada do backup-agent). Cada pedido mutável fica no registo de auditoria
   com o ator (`X-Kaxafirme-Actor`: instalação e utilizador).
5. **Container restrito.** `--read-only`, `--security-opt no-new-privileges`, `--cap-drop ALL`
   com só as capacidades necessárias para ler e escrever volumes (`DAC_READ_SEARCH`,
   `DAC_OVERRIDE`, `CHOWN`, `FOWNER`), limites de memória, CPU e PIDs, `/tmp` em tmpfs `noexec`.
   O acesso ao `docker.sock` é inerente à função (gerir Docker); por isso o agente nunca
   aceita comandos fora da allowlist.
6. **Integridade da injeção.** O binário é enviado por SSH com verificação SHA-256 antes do
   `docker build` (como no agente v1).

## Componentes no servidor

| Componente | Função |
| --- | --- |
| `kaxafirme-agent-v2` (container) | API HTTP em loopback, coletor de monitorização, operações Docker, backups e restores. |
| Volume `kaxafirme-agent-data` | `/data/agent.db` (SQLite, WAL), `/data/token`, artefactos temporários de backup. |
| SQLite embutido | Base de dados partilhada: configuração por namespace com revisões (concorrência otimista), registo de instalações KaxaFirme, auditoria, histórico de execuções e alertas. |

Escolhemos SQLite embutido (driver Go puro, sem CGO) em vez de um container Postgres.
Todos os KaxaFirme passam pela API do agente, que é o único cliente da base de dados. Assim
não há outro serviço a consumir memória num servidor que já tem pouca margem, e o backup
da base é um ficheiro.

## Linguagem

Go. Os agentes v1 (coletor e backup-agent) já são Go e só usam a biblioteca padrão. O
binário estático (`CGO_ENABLED=0`) tem segurança de memória e gasta tipicamente
15–30 MB de RAM. A única dependência nova é o driver SQLite em Go puro.

## Ciclo de vida da injeção

Antes de injetar, o KaxaFirme verifica sempre o que já existe:

1. `docker inspect` às labels `io.kaxafirme.agent.protocol` e `io.kaxafirme.agent.version`
   de `kaxafirme-agent-v2`.
2. **Não existe:** instala e cria o volume de dados.
3. **Versão mais antiga do que a do KaxaFirme:** atualiza com um lock atómico (container
   `kaxafirme-agent-v2-lock`), para que dois KaxaFirme não atualizem ao mesmo tempo. O
   container antigo é renomeado e fica para rollback; o novo reutiliza o mesmo volume. Se
   o novo não responder a `/agent version`, o antigo é reposto.
4. **Mesma versão:** só garante que está a correr.
5. **Versão mais recente do que a do KaxaFirme:** não faz downgrade. Usa-o se o protocolo for
   compatível e avisa que este KaxaFirme está desatualizado.

## API (prefixo `/v2`)

| Método e caminho | Auth | Descrição |
| --- | --- | --- |
| `GET /v2/version` | não | Protocolo, versão e protocolo mínimo do cliente. |
| `GET /v2/snapshot` | sim | Último instantâneo de saúde (memória, disco, containers). |
| `GET /v2/subscribe` | sim | Stream NDJSON de saúde e estatísticas (parâmetros como no v1). |
| `GET /v2/processes` | sim | Processos geridos. |
| `POST /v2/clients/hello` | sim | Regista ou atualiza a instalação KaxaFirme (id, nome, utilizador, versão). |
| `GET /v2/clients` | sim | Instalações KaxaFirme que conhecem este servidor. |
| `GET /v2/config/{ns}` · `GET/PUT/DELETE /v2/config/{ns}/{key}` | sim | Configuração partilhada com revisão (`If-Match`). |
| `GET /v2/audit` | sim | Registo de auditoria. |
| `/v2/cicd/...` | sim | CI/CD de stacks: pipelines, verificação, webhooks e execuções (ver [cicd.md](cicd.md)). |
| `POST /v2/artifacts`, `POST /v2/docker/command`, `GET /v2/docker/usage`, `GET /v2/docker/volumes/{name}/size`, `POST /v2/docker/volumes/clone`, `POST /v2/restores/{kind}/{target}`, `GET /v2/system/memory`, `GET /v2/system/disk` | sim | Operações herdadas do backup-agent, com os mesmos contratos. |

## Fases

1. **Fundação (atual):** agente unificado v2 (coletor e operações do backup-agent), servidor
   em loopback com token, SQLite, auditoria e registo de clientes. No KaxaFirme: túnel SSH,
   cliente, verificação e atualização na injeção, e monitorização e operações de
   backup/restore pelo agente v2 com fallback para SSH.
2. **Migração de funções:** stacks (compose), objetos de bases de dados, exportação e
   importação, pgBackRest e recursos Docker passam a operações do agente.
3. **Autonomia:** agendador de backups no agente (os jobs, a retenção e os destinos são
   sincronizados a partir da configuração partilhada, com as credenciais cifradas com uma
   chave local do agente), alertas, clones entre servidores e builds de imagem.
4. **KaxaFirme só local:** a configuração por servidor sai da base central e passa a ser lida do
   agente; a base local guarda apenas os servidores conhecidos, as chaves SSH e as preferências.

## Compatibilidade

O agente v1 (`kaxafirme-server-agent-v1`) e o acesso por SSH continuam ativos durante a
migração. Cada funcionalidade migrada tenta primeiro o agente v2 e recorre ao caminho
atual se ele não estiver disponível. Variável `AGENT_V2_ENABLED` (por omissão `false`
até à validação em produção).

## Todos os KaxaFirme são servidos por igual

O agente **não recusa** KaxaFirmes por versão. Antes (agente ≤ 2.6.0) o container era criado com
`KXF_MIN_CLIENT_VERSION` igual à versão do KaxaFirme que o instalou, e as instalações mais antigas
(ou sem `KAXAFIRME_VERSION`) recebiam HTTP 426 e não conseguiam carregar domínios, limpeza nem
segurança. Desde o agente 2.6.1 o mínimo deixou de existir; um agente antigo com esse mínimo é
substituído na próxima ligação de qualquer KaxaFirme com agente ≥ 2.6.1. Uma instalação antiga
continua recusada por um agente ainda fixado até que um KaxaFirme atualizado se ligue ao servidor.

## Controlo de acesso dos KaxaFirme (standby e aprovação)

Um KaxaFirme novo que se liga a um servidor que já tem agente **fica em standby** até ser aprovado.
Antes de ser aprovado só consegue registar-se (`hello`), ver o seu estado (`GET /v2/clients/self`) e
pedir ou validar um código (OTP). Tudo o resto (monitorização, domínios, limpeza, segurança, CI/CD,
backups) responde `403 {"error":"standby","code":...}` com `client_pending`, `client_rejected`,
`client_unknown` ou `proof_mismatch`.

| Situação | Resultado |
| --- | --- |
| Primeiro KaxaFirme de um agente sem nenhum aprovado | Aprovado automaticamente (`decidedBy: bootstrap`). |
| KaxaFirme já registado antes desta versão (agente < 2.7.0) | Continua aprovado: a atualização não deixa ninguém de fora. |
| Qualquer outro KaxaFirme novo | `pending`, em standby. |

**Como sair do standby**
1. **Aceitação por alguém já aprovado.** Basta uma pessoa, noutro KaxaFirme aprovado, aceitar o pedido em
   página do servidor › separador Acesso (`POST /v2/clients/{id}/approve`). Quem decide nunca decide sobre si próprio.
2. **Código OTP por email.** O novo KaxaFirme pede um código; o agente envia-o para a lista de emails
   registada previamente e quem o recebe digita-o no novo KaxaFirme. O código tem 8 dígitos, vale 10 minutos,
   é guardado só com hash, admite 5 tentativas erradas (depois é descartado) e há no máximo 1 pedido por minuto
   e 5 por hora. O pedido só vai por email: o código nunca é devolvido ao KaxaFirme que o pediu.

**Identidade.** Cada KaxaFirme tem um segredo local (`installation-secret`) e envia-o em `X-Kaxafirme-Proof`.
O agente guarda apenas o hash; saber o identificador de uma instalação aprovada não chega para se fazer
passar por ela (`proof_mismatch`). Uma instalação registada antes dos segredos existirem é aceite até ao seu
primeiro `hello`, que passa a registar o segredo.

**Emails de OTP e SMTP.** Ficam no agente de cada servidor (página do servidor › Acesso › KaxaFirmes neste servidor › Códigos por email), porque
é o agente quem envia o email, mesmo sem nenhum KaxaFirme ligado. A palavra-passe SMTP é cifrada (AES-256-GCM)
com uma chave em `/data/access.key` e nunca é devolvida pela API. Só um KaxaFirme aprovado, com
`servers.manage`, altera esta configuração. SMTP sem cifra só é aceite para um relay em loopback.

**Notificações.** O backend consulta os agentes a cada minuto (`AGENT_ACCESS_NOTIFY_INTERVAL_SECONDS`,
`AGENT_ACCESS_NOTIFICATIONS=false` desativa): os pedidos pendentes aparecem no centro de notificações e são
enviados pelos canais de alerta (email, WhatsApp). O agente guarda um aviso por pedido
(`config/access-notices`), por isso com vários KaxaFirme ligados só o primeiro envia a mensagem.

**Acesso de emergência.** Se não restar nenhum KaxaFirme aprovado (por exemplo o único foi recusado por engano)
e não houver emails de OTP, a partir de um shell no servidor:

```sh
docker exec kaxafirme-agent-v2 /agent clients list
docker exec kaxafirme-agent-v2 /agent clients approve <id-da-instalação>
```

### O que esta camada protege, e o que não protege

É uma barreira ao nível do agente e das operações que ele faz (que usam o `docker.sock`). **Não é uma
barreira ao nível do SSH:** quem tem SSH com acesso ao Docker consegue, por `docker exec`, ler o token do
agente (`/agent token`), usar os comandos locais acima ou usar o Docker diretamente. Por isso o SSH continua a ser o
perímetro de confiança do servidor. Os comandos locais do agente (`kaxafirme/ssh-confirm`, `host/firewall-remove`,
`host/clients`) não passam pela aprovação, porque correm no próprio servidor com o token do volume de dados.
O caminho de backup por SSH, anterior ao agente, também não passa por ela.

Uma verificação adicional na própria sessão SSH (PAM ou `ForceCommand`) não faz parte desta versão. Teria de
ser opt-in por servidor, com falha aberta por omissão, um prazo curto de resposta, um acesso de emergência
independente do agente e reversão automática da configuração do `sshd`.

## Banimento e cofre de senhas (agente 2.14.1)

Um KaxaFirme pode ser **banido** de um servidor (`POST /v2/clients/{id}/ban`, com motivo, ou
`agent clients ban <id>` no servidor). Banido, responde-se-lhe sempre `403 client_banned`: não se
regista, não pede nem valida códigos, e os pedidos que tiver abertos são cortados. O banimento
esquece os códigos pendentes, retira-o do cofre, substitui o token do agente e avisa por email.
`POST /v2/clients/{id}/unban` devolve-o ao estado «a aguardar»; aprovar um banido é recusado (`409
banned`). O banimento não retira chaves SSH: ver os limites em [vault.md](vault.md).

O agente guarda o **cofre de senhas** do servidor (`/v2/vault/...`) como blocos opacos: a cifra, os
membros e a renovação da chave estão descritos em [vault.md](vault.md).

## Segundo fator nos logins SSH (agente 2.8.0)

Depois de o SSH autenticar, um login que o KaxaFirme não conhece fica **retido** até alguém o aprovar num
KaxaFirme já aprovado, ou até ser digitado o código que o agente envia por **email e WhatsApp**. Fica em
página do servidor › Acesso › Segundo fator no login SSH (assistente em cinco passos: email, WhatsApp, chave mestra, consola, ativar), é opt-in por servidor e traz três modos:
`off`, `observe` (deixa entrar, regista e avisa) e `enforce` (retém até aprovar).

**Ligar o WhatsApp por QR.** No passo WhatsApp, «Mostrar QR» faz o mesmo que as Definições: o KaxaFirme cria na sua
Evolution API uma instância própria do servidor (`kaxafirmeagente<servidor><id>`, nunca a dos alertas), mostra o QR
e, enquanto espera, lê o estado de 5 em 5 segundos até ficar ligado. O agente recebe o endereço, a instância e a
chave (por isso exige gerir servidores **e** definições); os números que recebem o código partem dos números de
alerta do KaxaFirme e editam-se em «Números e configuração manual», onde continua a ser possível usar uma Evolution
API própria.

**Copiar do KaxaFirme.** Em vez de preencher o SMTP e o WhatsApp à mão, o assistente oferece copiar os do próprio
KaxaFirme (emails de alerta, `SMTP_*`, instância e números do WhatsApp e `WHATSAPP_API_KEY`). A cópia é feita pelo
backend: as palavras-passe e a chave nunca chegam ao navegador, e exige gerir servidores **e** gerir definições.

### Sessões SSH abertas

O separador Acesso do servidor e o separador Sessões da página Segurança listam as sessões SSH abertas (utilizador,
terminal ou sem terminal, origem, início e o que estão a executar), mais os logins retidos à espera de aprovação, e
permitem terminar as de outras origens. O backend lê o anfitrião por SSH (`ss` e `ps`, com o mesmo acesso
privilegiado do instalador) e decide as proteções:

- **A ligação do próprio KaxaFirme não se termina**: qualquer sessão com o mesmo endereço de origem do comando que
  lista (`$SSH_CONNECTION`), isto é, o seu terminal, o túnel para o agente e a própria operação.
- **Origem não provada, nada de terminar**: sem socket correspondente (ou sem `ss`) a sessão fica protegida.
- Antes de terminar, a lista é lida de novo e o pedido tem de descrever o mesmo processo (pid, utilizador e origem),
  para nunca atingir um pid reutilizado; o `kill` ainda confirma que o processo é `sshd: <utilizador>@…`.
- As linhas de comando podem trazer segredos: só quem gere servidores as vê, e palavras-passe, tokens, variáveis
  `*_PASSWORD`/`*_TOKEN`, `Bearer` e credenciais em URLs são ocultados (melhor esforço, não garantido).
- Limite conhecido: dois KaxaFirme atrás do mesmo IP público protegem-se um ao outro; para cortar o acesso de outro
  KaxaFirme usa-se «Recusar» na lista de KaxaFirmes (o próprio aparece marcado e não pode ser recusado).

### Como funciona

- **O que impõe** é um *hook* de sessão do PAM (`pam_exec`) no anfitrião, instalado por um script que o próprio
  agente imprime (`agent sshgate script <ação> …`, por isso a versão acompanha sempre a do agente). Cobre
  sessões, comandos e túneis `ssh -L`/`-N`: testado num sshd real.
- **Quem nunca espera**, decidido pelo próprio anfitrião sem depender do agente nem do Docker
  (`/etc/kaxafirme/sshgate.conf` e `sshgate.trust`):
  1. as chaves de confiança (a que cada KaxaFirme usa para entrar e a chave mestra), por impressão digital;
  2. os utilizadores de emergência.
- **O resto** pergunta ao agente (`docker exec kaxafirme-agent-v2 /agent sshgate check …`), com **3 s** para
  responder. Um login novo fica pendente: recebe um código de 8 dígitos (10 min, 5 tentativas), enviado por
  email e WhatsApp, e espera até ao prazo configurado (15 a 600 s, por omissão 120) por uma aprovação ou pelo
  código (`POST /v2/sshgate/logins/{id}/verify`, que também funciona a partir de um KaxaFirme em standby).
  Se ninguém aprovar, **é recusado em qualquer modo de falha**. Uma aprovação vale 15 min para o mesmo
  utilizador, origem e chave. No máximo 3 logins pendentes por origem em 10 min (protege a caixa de entrada).
- **Se o verificador não responder** (agente parado, Docker em baixo, 3 s excedidos) aplica-se o modo de falha:
  `open` deixa entrar (por omissão) e `closed` recusa. A falha fechada é uma escolha explícita.

### O que o agente vê de um login

| Dado | Origem | Nota |
| --- | --- | --- |
| IP de origem | `PAM_RHOST` | O IP **tal como o servidor o vê**: normalmente o IP público do último NAT, não o IP privado do cliente. Atrás de CGNAT, VPN ou jump host é o do NAT, da VPN ou do jump host. |
| Utilizador Unix | `PAM_USER` | |
| Chave pública usada | `SSH_AUTH_INFO_0` | Só com `ExposeAuthInfo yes`, que o instalador ativa (ficheiro em `sshd_config.d` ou no topo de `sshd_config`). Guarda-se a impressão digital. |
| Porta de origem e IP do servidor | `SSH_CONNECTION` | Ainda não são guardados. |

Não vê o endereço MAC, a localização, o nome da máquina nem o sistema ou versão do cliente.

### Requisitos para ativar o modo obrigatório

O agente recusa `enforce` (`409 not_ready`) enquanto não houver **pelo menos dois** destes fatores e um deles for um canal que entregue o código (email ou WhatsApp), senão ninguém poderia libertar um login retido. O modo de observação não exige nenhum. Em observação, um login que entra fica registado como `observed` (histórico, nunca retido) e não é registado nem avisado de novo para o mesmo utilizador, origem e chave durante 15 minutos.

1. **Email de recuperação** configurado e com um envio de teste concluído com sucesso.
2. **WhatsApp** (Evolution API: endereço, instância, chave e números) configurado, com envio de teste
   **confirmado pela API**. A chave fica cifrada no volume do agente. Mudar o destino invalida o teste anterior.
3. **Chave mestra** descarregada. É uma chave ed25519 gerada no pedido e **nunca guardada**: a privada só
   existe na resposta que se descarrega, a pública entra no `authorized_keys` do utilizador SSH do servidor e
   a impressão digital fica no agente e na lista do anfitrião. Gerar outra invalida a anterior.
4. **Consola do fornecedor (KVM/VNC)** confirmada por uma pessoa. O KaxaFirme não consegue verificar isto
   sozinho: é uma declaração, registada com a nota e a data.

### Ativação segura (e reversão automática)

Para ativar ou alterar o gate, o backend: (1) pede ao agente para validar os requisitos antes de tocar em
nada; (2) arranca no anfitrião um **dead-man** que desfaz tudo ao fim de 120 s se ninguém confirmar;
(3) corre o instalador (`sshd -t` antes e depois, cópia de segurança em `/var/backups/kaxafirme-sshgate/`,
recusa-se se `UsePAM no`, se o `sshd` já estiver inválido ou se faltar `pam_exec.so`, e a linha do PAM, que
é a ativação, vai por último); (4) abre uma **ligação SSH nova** com o gate ativo, que tem de entrar; (5) só
então confirma. Qualquer falha desfaz tudo e põe o modo do agente em `off`.

Sem root, o instalador corre num auxiliar privilegiado de curta duração (`docker run --privileged --pid=host`
+ `nsenter`), que só precisa do acesso ao Docker que o KaxaFirme já tem.

### Estratégias de recuperação, cada uma testada à parte

Testadas por `services/server/agent/sshgate/e2e/run.sh`, que levanta um container com sshd real, PAM, o agente e
servidores falsos de email e WhatsApp:

| Situação | Como se entra | Testado |
| --- | --- | --- |
| Agente parado, falha fechada | Chave mestra | ✔ |
| Agente parado, falha fechada | Utilizador de emergência (mesmo com chave desconhecida) | ✔ |
| Agente parado | Falha aberta deixa entrar; falha fechada recusa (como desenhado) | ✔ |
| Agente bloqueado (não responde) | O limite de 3 s aplica-se: ≤ 10 s no teste, chave mestra sem demora | ✔ |
| Docker ausente ou agente inalcançável | Modo de falha; chave mestra sempre | ✔ |
| Ninguém confirma a alteração | O dead-man remove a linha do PAM e a opção do sshd | ✔ |
| Uma ligação nova confirma | O dead-man é cancelado e o gate fica ativo | ✔ |
| `sshd -t` recusa a configuração | O instalador pára e restaura (`sshd_config` idêntico byte a byte) | ✔ |
| `sshd` já inválido, ou `UsePAM no` | O instalador recusa sem alterar nada | ✔ |
| Consola do fornecedor (root) | Apagar a linha do PAM; `MODE=off` no ficheiro do anfitrião; `agent sshgate script rollback \| sh`; apagar o ficheiro de definições | ✔ |
| O ficheiro do hook desaparece | Uma guarda no PAM ignora o gate: **ninguém fica trancado** | ✔ |
| O hook existe mas falha sempre | Recusa tudo; recupera-se pela consola | ✔ (documentado) |

Comando de emergência, como root na consola do fornecedor:

```sh
docker exec kaxafirme-agent-v2 /agent sshgate script rollback | sh
```

### Limites que importa conhecer

- **As chaves de confiança passam sem verificação.** Quem roubar a chave que um KaxaFirme usa, ou a chave mestra,
  entra sem ser retido, e hoje nada o assinala. É a lacuna a fechar a seguir (aviso de uso da chave mestra, de
  IP nunca visto por chave, chave-isca).
- Cada KaxaFirme tem a sua chave SSH: um KaxaFirme aprovado depois de o gate estar ativo tem de usar
  «Sincronizar a chave deste KaxaFirme»; até lá os seus logins ficam retidos como os de um desconhecido.
- A confirmação da consola é uma declaração, não uma verificação.
- O envio do código por email/WhatsApp depende de esses serviços estarem de pé; se ambos falharem, o login pode
  ainda ser aprovado por outro KaxaFirme.
- O caminho `docker run --privileged … nsenter` (instalação sem root) **não foi exercitado** nos testes, porque
  isso alteraria o PAM da máquina de desenvolvimento. O que passa por ele (o script, a ordem, a deteção de
  erros) está testado; o `nsenter` em si não.
- O hook corre em cada login SSH autenticado de um desconhecido; o seu custo é uma chamada ao agente (≤ 3 s).
