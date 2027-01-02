# Serviços partilhados

Várias stacks do mesmo servidor podem usar um só serviço de infraestrutura gerido pelo KaxaFirme (KXF), em vez de cada uma
correr o seu. Pensado sobretudo para stacks de teste e desenvolvimento. Exige Docker 28 e Compose 2.33.1, ou mais recentes.

## Isolamento

| Tipo | Como cada stack fica separada |
| --- | --- |
| PostgreSQL, MySQL/MariaDB, MongoDB, S3 | Um só servidor; utilizador, password, bases de dados ou buckets próprios, sem acesso aos das outras |
| Redis, Meilisearch, Centrifugo 5 | Um só processo principal, numa rede interna sem stacks. À frente, o gateway do KXF abre uma porta por stack (20001 a 20099), que só aceita o segredo dessa stack e só chega aos seus dados |

O gateway (`services/server/gateway`, Go) é um só contentor por serviço partilhado:

- **Redis**: 16 bases por stack (`SELECT 0` a `15`), canais com o prefixo da stack, `FLUSHALL` só das suas bases, sem
  comandos de administração.
- **Meilisearch**: índices com o prefixo da stack e uma chave limitada a eles.
- **Centrifugo**: tokens reassinados, canais e utilizadores com prefixo, namespaces próprios; o RPC vai ao backend da própria
  stack.

Cada serviço partilhado tem a sua rede (`kxf-shared-<nome>`), usada como `external` só pelos serviços que precisam dele. Os nomes
no Compose (`postgres`, `postgres.dom`) continuam a funcionar.

## Deploy

1. Lê o Compose (`docker compose config`) e o `.env.template`.
2. Cria ou atualiza o lugar da stack em cada serviço partilhado.
3. Aplica a stack com um ficheiro Compose extra, que retira os serviços trocados e liga os consumidores à rede partilhada, e com
   os valores das variáveis trocados. As variáveis guardadas não mudam.

As variáveis são reconhecidas pelo nome que as imagens oficiais usam, ou pela diretiva `# @shared` (ver os guias de
`.env.template`). Um serviço com IP fixo, `network_mode` ou replica set não pode ser partilhado, e o KXF diz porquê.

Uma stack local (levantada à mão numa pasta) também pode usar serviços partilhados, sem conversão: ver [local-stacks.md](local-stacks.md).

O utilizador e as bases podem estar escritos no próprio Compose (`mongodb://app:${PASSWORD}@mongo.dom/app_logs`): o KXF troca-os
também no endereço.

## Escolher no formulário

- **Nova stack**: etapa «Infraestrutura». Se o projeto declarar `shared_services` no `kaxf.yml`
  ([manifesto](kxf-manifest.md)), vem escolhido o primeiro partilhado compatível.
- **Atualizar stack**: a mesma etapa, com o que o projeto recomenda. Uma mudança corre depois do backup e da atualização, com a
  versão nova já a funcionar. Se a cópia falhar, a stack fica atualizada e com os seus próprios serviços.

A escolha fica só no KXF. O projeto não muda, e um deploy local com `docker compose` usa sempre os seus próprios serviços.

## Backup

O «backup antes de atualizar» encontra as bases MongoDB da stack no serviço partilhado e copia só essas, um ficheiro por base.
Nos outros tipos, avisa que o componente não foi encontrado: faça o backup do contentor partilhado, que inclui todas as stacks.

## Migrar uma stack existente

No formulário de atualização ou no separador **Infraestrutura** da stack. A stack para enquanto os dados são copiados e a cópia é verificada antes de arrancar.
Se algo falhar, volta a como estava. O volume antigo fica guardado ao passar para partilhado. No caminho de volta, o conteúdo
desse volume é substituído pelos dados atuais.

## Limites conhecidos

- Um serviço partilhado parado ou sobrecarregado afeta todas as stacks que o usam. Não o use para produção sem pensar nisso.
- Uma stack com serviços partilhados não pode ser duplicada, guardada em snapshot nem mudada de servidor: os dados não estão nos
  seus volumes. Passe-a primeiro para isolada.
- PostgreSQL: a stack não é superuser. `role` exige um PostgreSQL 16 ou mais recente no serviço partilhado.
- PostgreSQL: papéis de nome fixo nas migrations (`flowdocs_runtime`) declaram-se em `kxf.shared.roles`. São comuns às stacks do
  mesmo projeto, mas não dão acesso à base de dados de nenhuma outra. O KXF recusa um nome que já seja o papel de outra stack.
- Redis: um script Lua lento bloqueia todas as stacks; em Lua, `PUBLISH` só aceita canais com o prefixo da stack.
- Na rede partilhada, um nome que não exista na própria stack pode resolver para o serviço de uma stack vizinha.
- Máximo de 99 stacks por Redis, Meilisearch ou Centrifugo partilhado.
- Eliminar uma stack sem os dados deixa-os guardados no serviço partilhado, até serem eliminados na página de gestão.

## Código

- `services/server/src/modules/shared-services`: deteção, plano, criação, migração e API.
- `services/server/gateway`: gateway. `services/app/src/pages/SharedServices.tsx` e
  `services/app/src/components/shared-services`: interface.
- Testes com Docker: `KXF_DOCKER_TESTS=1 node --import tsx --test src/modules/shared-services/*.docker.spec.ts`.
