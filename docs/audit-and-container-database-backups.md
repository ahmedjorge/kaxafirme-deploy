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


## Download e restauro de dados

Em **Descarregar dados → Backup (dump)**, a opção **Várias bases de dados** permite selecionar e filtrar bases. Cada base gera um ficheiro independente com as mesmas opções de conteúdo, gzip e, em PostgreSQL, formato personalizado. O navegador pode pedir autorização para vários downloads. Se uma exportação falhar, só as bases pendentes continuam selecionadas.

**Incluir utilizadores e permissões** guarda também contas:

- PostgreSQL: pacote `.tar`/`.tar.gz` com `manifest.json`, `dump.sql` ou `dump.dump`, `users.sql` e `grants.sql`. Os roles são globais ao cluster, incluindo hashes de credenciais, memberships e atributos. Owners e privilégios dos objetos permanecem no dump. Contas já existentes são mantidas e os seus atributos podem ser atualizados.
- MySQL/MariaDB: o mesmo pacote usa `SHOW CREATE USER` para contas e `SHOW GRANTS` para privilégios. No restauro, cria as contas antes dos dados e aplica os grants depois. Inclui contas de todo o servidor, exceto contas internas do motor; no modo de todas as bases, os schemas de sistema ficam fora do dump de dados.
- MongoDB: um dump de uma base usa `--dumpDbUsersAndRoles`; um arquivo de toda a instância já inclui contas. A seleção de coleções exporta apenas dados, sem esta opção.

Os pacotes contêm credenciais e exigem privilégios suficientes na origem. As contas dos motores SQL pertencem ao servidor, mesmo quando se descarrega apenas uma base. A opção não se aplica a CSV/JSON.

Em **Restaurar container → Ficheiro descarregado**, carregue um dos seguintes formatos:

| Ficheiro | Restauro |
| --- | --- |
| `.sql` / `.sql.gz` | `psql` ou cliente MySQL/MariaDB; o SQL pode mudar de base e aplicar contas incluídas no próprio script |
| `.dump` / `.dump.gz` | `pg_restore`, para uma base existente indicada no formulário |
| `.archive` / `.archive.gz` | `mongorestore`; para utilizadores de uma base, indique o nome original e ative o restauro de contas |
| `.tar` / `.tar.gz` | Lê o manifesto, valida o motor e aplica opcionalmente as contas; usa a base do manifesto se não indicar outra |
| `.csv` / `.json` | Acrescenta linhas à tabela/coleção indicada; em PostgreSQL/MySQL, base, tabela e colunas devem existir |

Para substituir objetos de um dump personalizado, ative **Apagar objetos existentes antes do restauro**. Um SQL simples executa os DROP que o próprio ficheiro contém. Ao omitir as contas de um pacote SQL, os roles referenciados por owners/grants devem já existir. Arquivos completos MongoDB podem aplicar contas automaticamente.

Nos motores SQL, CSV usa cabeçalhos e distingue `NULL` (campo vazio sem aspas) de texto vazio (`""`). Exportações MySQL antigas podiam perder essa distinção. JSON usa um array de objetos; o PostgreSQL converte os valores para os tipos das colunas, incluindo arrays e JSONB. Tabelas com colunas calculadas exigem retirar essas colunas do ficheiro antes da importação. CSV/JSON não repõe automaticamente sequências; ajuste-as quando importar identificadores explícitos.

O endpoint `POST /api/database-export/restore` recebe `multipart/form-data` (`file`, `serverId`, `containerName`, `spec` JSON), exige permissões de gestão de backups e servidores e valida o acesso ao servidor. O upload é guardado em disco, com o limite `BACKUP_RESTORE_UPLOAD_MAX_BYTES`, e é removido no fim. O restauro corre durante o pedido HTTP; o diálogo fica aberto até terminar. A extração de pacotes só aceita os ficheiros regulares conhecidos e recusa caminhos externos, links, entradas repetidas e conteúdo acima do limite. Requer Python 3.12 ou superior para importar CSV preservando campos vazios.

Validação de integração em containers descartáveis: `RUN_DATABASE_ROUNDTRIP=1 node --import tsx --test src/modules/jobs/services/database-roundtrip.integration.spec.ts` dentro de `services/server`.
