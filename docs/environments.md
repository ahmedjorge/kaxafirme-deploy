# Ambientes de trabalho

Em **Definições → Ambientes**, crie ambientes na raiz ou como filhos de outro ambiente. Ao editar, pode alterar o nome, o ambiente principal e os servidores vinculados. Um servidor pode estar em vários ambientes. Os filhos têm vínculos próprios: não herdam automaticamente os servidores do pai.

O seletor no canto inferior esquerdo guarda o ambiente de trabalho neste navegador. As páginas de stacks e servidores apresentam o ambiente selecionado. A página **Recursos** apresenta, nos servidores vinculados ao ambiente selecionado, as stacks desse ambiente, os recursos livres ou sem stack registada e os recursos de outros ambientes que estejam em uso por este (ver [Recursos por ambiente](#recursos-por-ambiente)).

Cada stack em gestão tem exatamente um ambiente. Nos formulários de criação, importação e duplicação, escolha o ambiente e um dos seus servidores. A opção **Migrar stack de ambiente**, disponível nas ações da stack e na lista de recursos, muda apenas a associação: o servidor, os containers e os dados permanecem no lugar. O servidor tem de estar vinculado ao destino.

Um ambiente só pode ser eliminado quando não tiver stacks nem subambientes. Para desvincular um servidor, migre primeiro as stacks desse servidor para outro ambiente. Não é possível mover um ambiente para dentro de si próprio ou de um dos seus descendentes.

## Dados existentes e instalação

A migração `20261202113000_environments` cria o ambiente inicial **Geral**, vincula os servidores existentes e atribui-lhe todas as stacks existentes. Novos servidores também são vinculados a Geral. Este ambiente permanece na raiz e não pode ser eliminado.

Aplique as migrações com `npm run prisma:deploy` em `services/server` antes de iniciar a versão nova do backend. Regere o cliente Prisma com `npm run prisma:generate`. O fluxo de arranque do container de produção já executa as migrações. Não substitua esta migração por `prisma db push`: há dados iniciais e um trigger de associação de servidores que fazem parte da migração SQL.

Os ambientes organizam o trabalho; as permissões existentes de utilizador, proprietário e grupo continuam a controlar o acesso. As APIs de recursos e de stacks continuam disponíveis dentro dessas permissões. `environmentId` acompanha as stacks nas respostas da API e nas atualizações em tempo real.

## API

- `GET /api/environments`: árvore representada por uma lista com `parentId`, `serverIds` e `stackCount`.
- `POST /api/environments`: criar com `{ name, parentId?, serverIds }`.
- `PATCH /api/environments/:id`: editar nome, pai e vínculos de servidores.
- `DELETE /api/environments/:id`: eliminar um ambiente vazio.
- `PATCH /api/stacks/:id/environment`: migrar com `{ environmentId }`.

A gestão de ambientes exige `settings.manage`. A migração de stacks exige `stacks.manage`, acesso à stack e ao servidor. As alterações à árvore, aos vínculos e às atribuições de stacks usam uma transação com lock PostgreSQL partilhado entre instâncias do backend.

## Verificação

Execute `make check-i18n`, o build do frontend e do backend e os testes de ambos os serviços.

O teste de integração com PostgreSQL cria e elimina uma base de dados temporária. Nunca limpa tabelas da base indicada na ligação:

```sh
cd services/server
ENVIRONMENT_TEST_ADMIN_URL='postgresql://USER:PASSWORD@HOST:5432/postgres' npm run test:environments
```

A conta da ligação precisa de permissão para criar bases de dados. O teste parte do schema anterior à funcionalidade, insere uma stack antiga e aplica a migração real antes de verificar a preservação dos dados, a árvore, os servidores partilhados, as permissões e a migração de stacks.

Na validação desta alteração, os 392 testes normais do backend passaram (o teste PostgreSQL condicionado é executado separadamente), assim como os 9 testes de integração dos ambientes. O percurso de criação de subambiente, associação de servidor, seleção rápida, visão global de recursos e migração de stack foi também verificado num navegador com respostas de API de teste. O build, a verificação TypeScript e o controlo de traduções passaram.

A execução final da suite completa do frontend passou 157 de 162 testes. As cinco falhas anteriores à funcionalidade foram reproduzidas no commit `455f999`: três em `ContainerRestoreDialog.test.tsx` e duas em `resources/list-kit.render.test.tsx`. O teste de `resources/ClassifyDialog.test.tsx` também apresentou uma falha intermitente na versão anterior. Os testes dos formulários alterados e da árvore de ambientes passam.

## Cores e identificação no cabeçalho

Cada ambiente tem uma cor hexadecimal (`#RRGGBB`). O ambiente atual aparece destacado no cabeçalho, onde também pode ser alterado rapidamente. A mesma cor identifica o ambiente no seletor da barra lateral, nas definições e nas listas de recursos.

Ao criar um ambiente, o formulário sugere uma cor viva. **Gerar outra cor** pede uma nova sugestão; o seletor de cor permite uma escolha manual. As sugestões comparam centenas de candidatos saturados em OKLab e escolhem ao acaso entre os que ficam a pelo menos 70 % da maior distância possível ao ambiente existente mais próximo, para que cada pedido devolva uma cor diferente. A grelha de candidatos roda aleatoriamente em cada sugestão e o formulário envia as cores já mostradas em `?avoid=#rrggbb,#rrggbb` para não as repetir. O texto sobre a cor do ambiente é branco enquanto o contraste chega a 3:1 e escuro nas cores claras. Com pelo menos um servidor registado, o formulário exige um servidor selecionado para guardar o ambiente. Com muitos ambientes, cores próximas podem ser inevitáveis; o nome do ambiente continua sempre visível.

`GET /api/environments/suggested-color` exige `settings.manage` e devolve `{ color }`. A criação/edição aceita `color` opcional; uma criação sem cor gera-a no backend dentro da transação de ambientes, enquanto uma edição sem cor preserva a anterior. Valores fora do formato hexadecimal são rejeitados.

A migração `20261204140000_environment_colors` adiciona o campo e atribui cores aos ambientes existentes, preservando o verde de Geral. Aplique-a antes de iniciar o backend atualizado.

## Recursos por ambiente

A página **Recursos** filtra o inventário pelo ambiente atual (`services/app/src/lib/environment-resources.ts`):

- **Stacks:** as do ambiente atual e os projetos Compose descobertos que ainda não foram registados.
- **Containers:** os das stacks do ambiente atual e os que não pertencem a nenhuma stack registada.
- **Volumes, redes e imagens:** os que nada usa, os que pertencem ou são usados por uma stack do ambiente atual, e os usados por containers sem stack. Um recurso criado por uma stack de outro ambiente aparece quando um container do ambiente atual o usa; fica oculto enquanto só stacks de outros ambientes o detêm ou usam.

As páginas de detalhe do servidor continuam a mostrar o inventário completo.

## Partilha de ambientes entre instalações KXF

KXF é o codename do KaxaFirme. Com o agente v2 ativo (`AGENT_V2_ENABLED=true`), cada ambiente vinculado a um servidor remoto é registado no agente desse servidor como um documento do namespace `environments` (`/v2/config/environments/{shareId}`), com nome, cor, ambiente principal, a instalação que o publicou e as instalações que o vinculam (`members`). O ambiente **Geral** nunca é partilhado. Não é necessária uma versão nova do agente: usa a configuração partilhada com revisões já existente.

Cada KaxaFirme sincroniza a cada 60 s (`ENVIRONMENT_SHARE_SYNC_INTERVAL_SECONDS`, mínimo 15), depois de cada alteração a ambientes e a pedido, em **Definições → Ambientes → Sincronizar**:

1. **Receber.** Um documento desconhecido cria o ambiente local, vinculado a esse servidor, com a indicação "Recebido de …". Se já existir aqui um ambiente com o mesmo nome (sem distinguir maiúsculas, acentos ou espaços), nada é criado: fica por resolver.
2. **Publicar.** Os ambientes locais vinculados ao servidor entram no respetivo documento (ou criam-no). Ao desvincular o servidor ou eliminar o ambiente, a instalação sai do documento; o último a sair remove-o.

Resolução de conflitos, em **Ambientes partilhados**:

- **Mesclar:** o ambiente recebido passa a ser o ambiente local escolhido (por omissão, o que tem o mesmo nome). Os servidores onde ele existe são vinculados ao ambiente local e as duas identidades ficam associadas, sem duplicados.
- **Ocultar:** o ambiente recebido é ignorado neste KaxaFirme e continua disponível nos outros. **Mostrar** volta a recebê-lo na sincronização seguinte.

Na lista de ambientes, **Mesclar com outro ambiente** junta dois ambientes locais (stacks, subambientes, servidores e identidades partilhadas passam para o destino). Um ambiente recebido tem **Ocultar** em vez de eliminar; eliminar um ambiente que outros KaxaFirme ainda vinculam também o deixa ocultado, para não voltar a ser recebido.

Regras a ter em conta:

- Só a instalação que publicou o ambiente propaga alterações de nome e cor; as outras aplicam-nas se não tiverem personalizado o ambiente localmente. Renomear num KaxaFirme que apenas recebeu o ambiente é uma alteração local.
- Um servidor desvinculado localmente não volta a ser vinculado enquanto o documento se mantiver no agente.
- Um KaxaFirme em standby no agente não recebe nem publica ambientes até ser aprovado.
- Uma instalação que deixe de existir sem desvincular os seus ambientes permanece em `members`; o documento só desaparece quando todas as instalações saírem.

API (`settings.manage`): `GET /api/environments/shares`, `POST /api/environments/shares/sync`, `POST /api/environments/shares/:shareId/{merge|hide|restore}` (`merge` recebe `{ environmentId }`) e `POST /api/environments/:id/merge` com `{ environmentId }` de destino. `GET /api/environments` inclui `shared` e `receivedFrom`.

### Atualização de instalações existentes

Cada instalação que gere o mesmo servidor pode atualizar o backend e o painel a partir da branch `main`. Num checkout de produção com Docker Compose, executar na raiz do projeto (usar o ficheiro de ambiente dessa instalação):

```sh
git pull --ff-only --recurse-submodules
git submodule update --init --recursive
docker compose --env-file .env.main build backend frontend
docker compose --env-file .env.main up -d --no-deps --no-build --wait backend frontend
```

O backend aplica a migração no arranque. Depois da atualização, cada instalação aprovada publica o seu inventário no agente e recebe o das restantes no ciclo de sincronização. Uma instalação desligada retoma quando voltar a ligar-se. Em **Definições → Ambientes → Sincronizar**, é possível antecipar o ciclo.

A posição de uma stack é partilhada pelo nome da stack dentro do servidor. O destino usa a identidade partilhada do ambiente, mesmo quando as bases atribuem IDs locais diferentes. Em caso de edições concorrentes, prevalece a primeira alteração aceite pelo agente para a revisão em causa. Os subambientes também recebem as opções de agregação e de entrada em ambientes vazios.

Nas páginas de stacks, targets e domínios, os administradores podem consultar os registos de gestão publicados pelas outras instalações. Cada publicação inclui o nome e o tipo de recurso ou os domínios associados. O agente continua a gerir os backups e os sites ativos. Credenciais, ficheiros de ambiente, configurações executáveis e permissões de utilizadores permanecem na instalação que os gere.
