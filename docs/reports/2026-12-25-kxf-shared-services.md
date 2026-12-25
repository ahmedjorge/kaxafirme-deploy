# Serviços partilhados: evidências e limites (v1.16.0)

Guia: [shared-services.md](../shared-services.md).

## Verificado (Linux x86-64, Docker local)

- Isolamento, por tipo, com servidores reais (PostgreSQL, MySQL/MariaDB, MongoDB, S3, Redis, Meilisearch, Centrifugo 5): duas
  stacks no mesmo serviço, cada uma sem acesso aos dados, utilizadores e canais da outra.
- Migração com dados nos dois sentidos, por tipo (o Centrifugo não guarda dados), incluindo papéis, políticas RLS, extensões e sequências do PostgreSQL.
- Ponta a ponta com o servidor do KXF e uma base de metadados real: duas stacks (uma por Compose, outra por Git com dois
  ficheiros e `@shared`) partilham PostgreSQL e Redis, migram e voltam a isoladas com os dados.
- As 10 migrations do FlowDocs em duas stacks no mesmo PostgreSQL 16; `setup_02_permissions.sh` do FlowCore e do DRCAE sem
  superuser, duas vezes seguidas, em duas stacks.
- Suites do servidor, da interface e do `cli/`, `check-i18n` e typecheck da interface. Página e separador vistos em Chrome, a
  1360 e 400 px, com respostas da API simuladas.

## Limites

- O percurso de deploy pelo agente de CI/CD e a arquitetura arm64 não foram testados. Nenhuma stack real foi migrada.
- Evolution API: ainda não pode ser partilhada; o PostgreSQL e o Redis que ela usa podem.
- Não partilháveis hoje, com o motivo mostrado na interface: MongoDB e Redis ligados sem password nem endereço declarado no
  Compose, serviços com IP fixo, replica sets e Centrifugo 6.
