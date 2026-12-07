# Changelog

## Unreleased
### Chat 5599805a-6db8-4445-84e7-708f155a8de4 (2026-12-07)

_(reserved — no entries yet)_


### Chat 5a4a621c-437c-46b2-9f01-e95f3c0cc400 (2026-12-03)

_(reserved — no entries yet)_


### Chat e9bc8f79-f600-480b-ba05-f0e47e6799b9 (2026-12-02)

- Download de dumps permite selecionar várias bases de dados e descarregar um ficheiro por base, com opções partilhadas e repetição apenas das exportações pendentes em caso de erro.
- Exportação opcional de utilizadores/permissões em pacotes SQL ou arquivos MongoDB e restauro por upload de SQL, pg_dump personalizado, arquivos nativos, pacotes TAR e CSV/JSON, com traduções pt-PT/en-US e validação de integração.


### Chat 0b5842ff-0324-48ff-b8df-9c7873a6a984 (2026-12-02)

- Backup instantâneo e configuração de recursos selecionados reutilizam os formulários de regras e planos, com modalidade e opções por alvo, confirmação antes da execução e suporte a recursos independentes.
- Painel de operações mantém-se abaixo dos diálogos para permitir configurar novos backups enquanto existem jobs em execução.

- Backend de backup instantâneo com regras configuráveis sem targets/agendas permanentes, preservação de modalidades e destinos, e restauro de dumps únicos entre servidores.

- Restauro ao vivo com descoberta atualizada em todos os servidores e ambientes, prioridade ao contexto do destino e indicação de origens paradas ou servidores indisponíveis.

- Ambiente atual destacado no cabeçalho, com cores configuráveis e sugestões automáticas de cores vivas por distância visual; cores mantidas nos seletores e listas, com migração dos ambientes existentes.

- Integradas na `main` todas as branches locais e remotas do projeto e dos submódulos, preservando as funcionalidades atuais nos conflitos.
- Gestão de ambientes em árvore nas definições, com criação, edição, eliminação e associação de um servidor a vários ambientes.
- Seletor rápido do ambiente de trabalho na barra lateral; listas de stacks e servidores por ambiente e vista global de recursos com identificação do ambiente.
- Ambiente único por stack, escolha do ambiente na criação/importação/duplicação e migração entre ambientes sem mover ou reiniciar containers.
- Migração dos dados existentes para Geral e proteção contra ciclos, eliminação de ambientes ocupados e desvinculação de servidores com stacks.
- Traduções pt-PT/en-US, testes de integração PostgreSQL e documentação em `docs/environments.md`.


### Chat 6d61c367-7af1-4d30-96b2-979fdd88a183 (2026-11-24)

_(reserved — no entries yet)_
