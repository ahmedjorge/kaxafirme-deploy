# Restore de volume por link ou ficheiro

Na gestão de volumes de um servidor, abra **Restaurar Volume** e escolha **Link/URL** ou **Ficheiro**. Para um link, cole o URL HTTP/HTTPS de um arquivo TAR ou TAR.GZ completo. Para um ficheiro, selecione o arquivo no computador. Ambos restauram diretamente para o volume escolhido, sem cadastrar um target.

O restauro baixa o arquivo do link ou recebe o upload para armazenamento temporário com limite de tamanho e reserva de espaço. O executor de restore extrai o arquivo em staging e copia os dados anteriores para rollback durante a substituição. Os containers que usam o volume são parados e não reiniciam automaticamente. Acompanhe a conclusão no painel de operações antes de iniciá-los.

Endpoints autenticados:

- `POST /api/backups/volume-url-restore`: JSON com `volumeName`, `serverId`, `url` e `operationId` opcional.
- `POST /api/backups/volume-upload-restore`: multipart/form-data com `volumeName`, `serverId`, `operationId` opcional e `file` (TAR ou TAR.GZ).

Ambos requerem permissões de gestão de backups e servidores, além do acesso ao servidor escolhido. Sem `serverId`, somente administradores podem restaurar no Docker local do backend. O upload aceita, por omissão, até 10 GiB; `BACKUP_RESTORE_UPLOAD_MAX_BYTES` altera esse limite.

Para volumes PostgreSQL, use a mesma versão principal do cluster e extensões compatíveis. Este fluxo extrai o volume completo; não converte o banco nem executa `pg_dump`.

## Validação do fluxo por URL em 24/11/2026

- Builds Docker do backend e frontend concluídos.
- O endpoint recusou pedidos sem autenticação (401), nomes de volume inválidos (400) e servidores inexistentes (404).
- O arquivo completo `backup_stp24-dev_pg_home_2026-11-24T00-00-04-349Z.tar.gz` foi restaurado em `stp24-deploy_pg_home` pelo endpoint de URL.
- A operação reportou sucesso pelo canal de eventos do Kaxafirme; a quantidade de targets permaneceu inalterada.
