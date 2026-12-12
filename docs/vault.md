# Cofre de senhas

O KaxaFirme (KXF) guarda senhas de sistemas num cofre cifrado, para que deixem de circular por
mensagens. Há dois tipos de cofre:

- **Cofre do servidor** — um por servidor gerido. Fica guardado **no próprio servidor**, pelo agente
  v2, e é partilhado pelos KXF que têm acesso a esse cofre.
- **Cofre privado** — um por pessoa. Fica **só na instância do KXF dessa pessoa**, cifrado com uma
  senha-mestra que só ela conhece. Nunca é enviado para um servidor gerido.

As senhas podem ser **exportadas e importadas** (um ou vários servidores de uma vez, e o cofre
privado) num ficheiro `.kxfvault` protegido por uma senha forte definida na exportação.

Este documento descreve o que o cofre protege, como, e — com a mesma importância — o que **não**
protege.

## Onde usar

- **Cofre** (menu lateral, `/vault`): senhas privadas, cofres dos servidores, exportar e importar.
- **Servidor → Cofre**: o cofre desse servidor.
- **Servidor → Acesso → KaxaFirmes neste servidor**: banir um KXF e levantar o banimento.

Permissões: `vault.view` (ver entradas, sem senhas), `vault.reveal` (revelar e copiar),
`vault.manage` (criar o cofre, gerir entradas e acessos, renovar a chave), `vault.export` (exportar e
importar). O cofre privado é de cada utilizador autenticado e não depende destas permissões. Tokens
de API não têm acesso a nenhuma parte do cofre.

## Cifra de ponta a ponta

O agente e o servidor gerido guardam apenas blocos opacos. Nomes, utilizadores, endereços, notas e
senhas são cifrados no backend do KXF antes de saírem para o servidor.

| Elemento | Como |
| --- | --- |
| Chave do cofre (DEK) | 32 bytes aleatórios por cofre de servidor. |
| Entradas | AES-256-GCM, um bloco para os metadados e outro para o segredo; o identificador do cofre, o da entrada e a parte (`meta`/`secret`) entram como dados autenticados, por isso um bloco não pode ser trocado por outro. |
| Chave para cada KXF | A DEK é embrulhada para a chave pública X25519 de cada instalação (X25519 efémero + HKDF-SHA256 + AES-256-GCM), ligada ao cofre, à versão da chave e à instalação. |
| Chave da instalação | Par X25519 criado no primeiro uso, guardado cifrado no volume de dados do KXF (`KXF_VAULT_KEY_FILE`, por omissão `vault-key` ao lado do identificador da instalação). |
| Chave de recuperação | Chave privada X25519 mostrada **uma única vez** (55 caracteres em 11 grupos). Não fica guardada em lado nenhum. |
| Cofre privado | Chave derivada da senha-mestra com scrypt (N=2^16, r=8, p=1); a senha-mestra tem de ter 12+ caracteres com quatro classes e ser diferente da palavra-passe da conta. |
| Ficheiro de exportação | Conteúdo comprimido e cifrado com AES-256-GCM, chave derivada da senha da exportação com scrypt; o cabeçalho é autenticado. Senha com 16+ caracteres e quatro classes, diferente da palavra-passe da conta. |

O agente guarda as entradas numa base SQLite no seu volume de dados; uma cópia dessa base, ou do
disco do servidor, não revela nenhuma senha nem nenhum nome.

## Quem entra num cofre de servidor

1. Quem cria o cofre fica com a chave e recebe a chave de recuperação.
2. Outro KXF aprovado no servidor **pede acesso**; o pedido leva a chave pública dessa instalação.
3. Um membro **dá acesso** depois de comparar, por outro canal, a **impressão digital** que os dois
   veem no ecrã. Só então a chave do cofre é embrulhada para o novo membro.

Estar aprovado no agente não chega para ler o cofre: o agente nunca tem a chave.

### O servidor não decide quem é membro

Um servidor comprometido controla a base de dados do agente. Por isso:

- Cada membro tem uma **prova** feita com a chave do cofre por quem o deixou entrar. O agente
  guarda-a, mas não a consegue produzir. Um membro acrescentado pelo servidor aparece como **Não
  verificado** e **não recebe a nova chave** na renovação seguinte.
- Cada KXF **lembra-se do cofre que conheceu** em cada servidor (identificador, versão da chave e
  uma marca que só a chave dá, guardados cifrados no KXF). Em cada renovação, a chave antiga fica
  cifrada com a nova (histórico de chaves), o que permite a cada membro confirmar que a chave atual
  descende da que conhecia. Um cofre trocado por outro, ou com uma versão anterior, é **recusado**
  (`vault_replaced`) antes de alguém lá guardar uma senha. Só quem pode gerir o cofre o volta a
  aceitar, em **Confiar neste cofre**, e deve fazê-lo apenas quando a equipa sabe porque mudou.

## Proteções ao usar

- **Confirmação da palavra-passe da conta** antes de revelar, criar, alterar, exportar, importar,
  dar ou retirar acesso; vale 5 minutos.
- **Cofre privado** desbloqueado com a senha-mestra durante 10 minutos, só em memória.
- 5 tentativas erradas em 10 minutos bloqueiam novas tentativas (`429`).
- A senha mostrada oculta-se ao fim de 30 segundos e a área de transferência é limpa 30 segundos
  depois de copiar.
- As respostas do cofre levam `Cache-Control: no-store`; o registo de auditoria do KXF nunca guarda
  o corpo dos pedidos do cofre.
- O agente regista **quem abriu cada senha** (e cada exportação ou renovação, que leem tudo) e
  limita a 120 aberturas por minuto por instalação.
- Cada alteração guarda a versão anterior da entrada; editar exige a revisão atual (alterações
  simultâneas não se sobrepõem em silêncio).

## Renovar a chave e retirar acessos

Retirar um membro, ou bani-lo, marca o cofre como **a renovar**: nada pode ser alterado até um
membro gerar uma chave nova, cifrar de novo todas as entradas e embrulhá-la só para os membros que
ficam. A renovação é atómica no agente (ou todas as entradas mudam, ou nenhuma) e apaga as versões
antigas cifradas com a chave anterior. As entradas que o membro retirado **abriu** ficam marcadas
**por trocar**: renovar a chave não faz esquecer uma senha que já foi lida.

## Banir um KXF de um servidor

Em **Acesso → KaxaFirmes neste servidor → Banir** (ou `agent clients ban <id>` no servidor):

- o KXF deixa de poder usar o agente (`client_banned`) e os pedidos que tiver abertos são cortados;
- não volta com um código por email: só depois de alguém aprovado **levantar o banimento**, e fica
  então a aguardar aprovação como um KXF novo;
- perde o acesso ao cofre, que fica a renovar; se o KXF que bane é membro, renova logo a chave;
- o token do agente é substituído;
- os emails de aviso configurados recebem a notícia do banimento.

**O banimento não retira chaves SSH.** O agente só escuta em `127.0.0.1` e chega-se a ele por SSH.
Quem mantiver acesso SSH ao servidor como `root` (ou a um utilizador com acesso ao volume do agente)
consegue ler o novo token e contornar o banimento. Ao banir, retire também a chave SSH desse KXF em
**Chaves SSH**.

## Exportar e importar

- A exportação junta os cofres escolhidos (e, se pedido, as senhas privadas de quem exporta) num
  ficheiro `.kxfvault`. A senha não fica guardada: sem ela o ficheiro não abre.
- Na importação escolhe-se para onde vai cada origem do ficheiro (um servidor ou o cofre privado) e
  o que fazer às entradas que já existem: ignorar, substituir ou duplicar. A importação para um
  cofre de servidor é atómica.
- Formato: JSON `{"format":"kxf-vault-export","version":1,"kdf":{...},"nonce":...,"data":...}`; o
  conteúdo cifrado é um JSON comprimido com as origens e as entradas.

## Limites que importa conhecer

- **A cifra é feita no backend do KXF, não no navegador.** Quem controla o servidor onde o KXF
  corre (processo, memória, volume de dados) pode obter as chaves dessa instalação e as senhas que
  ela abrir. A senha-mestra do cofre privado protege os dados em repouso, não uma instalação
  comprometida enquanto o cofre está desbloqueado.
- **Um membro comprometido lê tudo o que o cofre tem.** Bani-lo e renovar a chave fecha o acesso
  futuro; as senhas que já leu têm de ser trocadas nos sistemas a que pertencem.
- **Um servidor comprometido pode apagar ou reter o cofre** (indisponibilidade) e vê quando e por
  quem as entradas são abertas, mas não o seu conteúdo. Reverter uma única entrada para uma versão
  anterior cifrada com a mesma chave não é detetado.
- **O primeiro contacto de um KXF com um cofre é de confiança** (não há nada anterior com que
  comparar). A comparação de impressões digitais ao dar acesso é o que protege esse momento.
- **O ficheiro de exportação depende só da sua senha.** Quem tiver o ficheiro e a senha lê tudo;
  guarde-os em sítios diferentes.
- **Sem chave de recuperação e sem nenhum KXF membro, o cofre de um servidor é irrecuperável.** Sem
  a senha-mestra, o cofre privado também.
- O cofre guarda credenciais e notas; não substitui os segredos das stacks nem as chaves SSH.
- O cofre do servidor exige o agente v2 (2.14.1 ou superior) e não existe no servidor local.

## API do agente (`/v2/vault`)

Todas as rotas exigem um KXF aprovado. O agente valida tamanhos, revisões e a pertença ao cofre, e
nunca recebe texto em claro.

| Rota | Descrição |
| --- | --- |
| `GET /v2/vault` | Estado, membros (com chave pública e prova), histórico de chaves. |
| `POST /v2/vault/init` | Cria o cofre (uma vez). |
| `POST /v2/vault/members/request` · `POST /v2/vault/members/{id}/grant` · `DELETE /v2/vault/members/{id}` | Pedir, dar e retirar acesso. |
| `GET/PUT /v2/vault/recovery` · `POST /v2/vault/recover` | Envelope de recuperação e reentrada com a chave de recuperação. |
| `GET/POST /v2/vault/items` · `PUT/DELETE /v2/vault/items/{id}` · `POST /v2/vault/items/{id}/open` | Entradas; `open` devolve o segredo cifrado e regista o acesso. |
| `GET /v2/vault/items/{id}/versions` · `GET /v2/vault/access` | Versões anteriores e registo de acessos. |
| `POST /v2/vault/export?for=export\|rotate` · `POST /v2/vault/import` · `POST /v2/vault/rotate` | Leitura completa, importação atómica e renovação da chave. |
| `POST /v2/clients/{id}/ban` · `POST /v2/clients/{id}/unban` | Banir e levantar o banimento. |

## Testes

- `services/server/agent`: `go test ./...` (cofre, importação atómica, renovação, banimento).
- `services/server`: `node --import tsx --test src/modules/vault/*.spec.ts` — a cifra e um teste de
  ponta a ponta com o cofre real do agente e duas instalações, incluindo um servidor hostil (membro
  forjado, cofre substituído).
