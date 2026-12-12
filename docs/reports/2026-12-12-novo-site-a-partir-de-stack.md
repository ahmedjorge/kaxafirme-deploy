# Domínios › Novo site a partir de uma stack (publish.template)

## Entrega

- Servidor: `StacksService.getStackPublishPlan` (template do repositório e branch da stack via `findPublishTemplate`,
  ambiente da stack e containers do projeto compose com aliases e portas na `wnet`);
  `DomainPublicationsService.stackTemplate` e `GET /api/domain-publications/:serverId/stack/:stackId/template`
  (resolve no servidor, associa o container, deteta conflitos de nome e de domínios, gera o site). Nada é publicado.
- App: o diálogo **Novo site** tem os modos «Site avulso» (sem alterações) e «Stack (publish.template)»
  (`StackTemplatePublisher`): escolha da stack, lista das publicações com domínios, destino, container, zonas,
  rotas por perfil, problemas e configuração nginx; publica as escolhidas pelo `POST` normal de publicações.
- Normas PT/EN: secção «Publicar a partir da página Domínios». i18n PT/EN de todo o texto novo.

## Segurança

- O ambiente da stack (com segredos) só é usado no servidor para resolver `{{VAR}}`; a resposta traz os valores
  já resolvidos que vão para o nginx (domínios, aliases), não o ambiente.
- Permissão de gestão de servidores; acesso à stack e ao servidor validados como nas outras operações.
- Leitura do template: ficheiro regular limitado, sem ligações simbólicas nem caminhos fora do repositório.

## Validações

- `node --import tsx --test`: 31 testes (3 novos de descoberta do template: raiz, junto do compose, sem template,
  ligação simbólica recusada).
- `make check-i18n` válido; `tsc` da app sem erros; `vite build` concluído.
- eslint: sem erros novos (os erros existentes nos ficheiros tocados mantêm-se iguais aos de antes).
- `tsc` do servidor: os 21 erros anteriores, todos em testes de outros módulos.

## Limites

- Só stacks Git (o template vem do repositório). Stacks de outras origens não aparecem.
- Os destinos das rotas para outros serviços são validados no formato, não contra os containers.
- Não testado contra um servidor real nesta entrega (sem acesso de publicação neste ambiente).
