# Auditoria, erros e bases de dados em containers

## Auditoria

A auditoria regista agora:

- utilizador, nome, e-mail e papel atual;
- página visualizada e instante de entrada;
- tempo permanecido na página quando ocorre navegação;
- ação administrativa semântica, recurso e resultado;
- método, endpoint, IP, user-agent, duração e request ID;
- severidade, categoria, fingerprint e diagnóstico dos erros.

Erros cujo stack começa em `chrome-extension://`, `moz-extension://` ou `safari-web-extension://` são classificados como externos. Eles não contam como falha da aplicação e são deduplicados por sessão/fingerprint.

## Backup de base de dados sem porta exposta

Para PostgreSQL ou MySQL:

1. Crie/edite um target e selecione o servidor.
2. Escolha `Executar dentro do container`.
3. Selecione o container sincronizado.
4. Revise ou edite o script apresentado.
5. Use `Testar origem` para validar o container e a ferramenta de dump.

O backend executa o script usando `docker exec`, recebe o dump por `stdout`, aplica compressão e envia o artefacto aos storages configurados. Nenhuma porta da base de dados precisa ser publicada.

O restore também usa `docker exec -i` com `psql` ou `mariadb/mysql` dentro do mesmo container.

Scripts personalizados são código privilegiado. Apenas administradores podem alterar targets; o conteúdo do script é ocultado nos logs de auditoria e o job regista um fingerprint SHA-256 para identificar exatamente a versão executada.

## Consulta de disco

A capacidade do filesystem é obtida diretamente com `df`, sem iniciar container auxiliar. `docker system df`, que pode demorar em hosts com muitas camadas e volumes, atualiza em segundo plano e fica em cache pelo período definido em `DOCKER_DISK_USAGE_CACHE_SECONDS`.

## Configuração e backup instantâneo de um recurso selecionado

As ações de containers, volumes, targets com recurso Docker e stacks usam o editor de regras dos planos de backup. O recurso já selecionado fica fixo: o utilizador escolhe a modalidade oferecida pela classificação do container e, quando aplicável, os parâmetros do dump, a preparação do pgBackRest ou outras opções.

- **Backup instantâneo** abre o editor antes de executar. Depois da confirmação, `POST /api/jobs/quick-rule` cria um job com uma cópia da regra, incluindo a modalidade, o script, os storages e a compressão. Não cria targets nem agendas persistentes e não altera a regra existente. Em seleções múltiplas, cada recurso é configurado e confirmado por ordem.
- **Configurar backup** abre o mesmo assistente dos planos, diretamente na regra, com um único alvo fixo. O nome e a agenda do plano podem ser ajustados no passo Plano. Não se podem adicionar, duplicar ou remover alvos neste fluxo. O mesmo assistente continua a permitir várias regras quando se cria um plano normal a partir da stack.
- Recursos independentes podem ter planos pelo `serverId`, sem serem importados como stacks. As validações de acesso ao servidor e de storages continuam a ser aplicadas.

O job instantâneo mantém os metadados necessários ao restauro. Dumps de bases de dados executados dentro de um container continuam disponíveis como origens compatíveis mesmo sem um target permanente ou depois de eliminar a regra original.

## Origens de restauro ao vivo

A lista usa uma descoberta atualizada em todos os servidores e ambientes acessíveis ao utilizador. A classificação determina as origens compatíveis. As origens do mesmo servidor e ambiente do destino aparecem primeiro; seguem-se as restantes, sem restringir a escolha ao ambiente de trabalho atual.

Containers parados aparecem desativados, com indicação de que precisam de ser iniciados. O próprio container de destino fica excluído. Falhas de descoberta ou classificação identificam os servidores afetados, e **Atualizar origens** permite repetir a consulta.
