# MongoDB partilhado na criação e na atualização de stacks (v1.18.0)

## O que muda

- `shared_services` no `kaxf.yml`: o projeto recomenda, o utilizador decide no formulário.
- «Atualizar stack» ganha a etapa «Infraestrutura» e envia `sharedServices` no `PUT /stacks/:id`. O servidor valida antes do backup e
  move os dados no fim, com a mesma operação do separador «Infraestrutura».
- Nomes escritos no Compose (`infra.literals`) são trocados nos endereços.
- O backup antes de atualizar encontra as bases da stack num MongoDB partilhado.

## Segurança

- O script do dump de um serviço partilhado é gerado no servidor. O que o cliente envia é ignorado, porque o contentor tem dados de
  outras stacks.
- A password do MongoDB vai por um descritor aberto, não pelos argumentos do `mongodump`. Os restauros, exportações e consultas ainda
  a passam nos argumentos.
- Mover serviços exige gerir stacks e acesso ao servidor do serviço partilhado.

## Testes

- Unitários do servidor e da interface.
- Com Docker: `shared-update.e2e.docker.spec.ts` (atualizar movendo, atualizar de novo, voltar atrás), `shared-dump.docker.spec.ts`.

## Limites

- Um MongoDB partilhado parado afeta todas as stacks que o usam.
- Uma stack com serviços partilhados não pode ser duplicada nem guardada em snapshot.
