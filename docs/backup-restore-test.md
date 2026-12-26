# Teste de restauro dos backups

Logo depois de criar um backup, o KaxaFirme (KXF) restaura-o num container ou volume temporário e isolado e diz se funcionou.
A opção existe em cada regra (target) do plano, começa ligada e aplica-se à instalação local e aos agentes autónomos a partir
do 2.20.0.

## O que acontece

1. O backup é criado e guardado como sempre.
2. O ficheiro é lido **do destino onde ficou guardado**, não da cópia local. O SHA-256 é comparado no fim.
3. É restaurado no servidor de origem, num ambiente descartável, e o resultado fica no job, no backup e no target.
4. Se passar, a retenção é aplicada.
5. Se falhar, o job termina com erro e é enviado um alerta. O backup é mantido e **a retenção não corre**: os backups
   anteriores podem ser os únicos bons. O job não é repetido automaticamente.

| Resultado | Significado |
| --- | --- |
| Aprovado | O restauro terminou sem erros. |
| Falhou | O restauro deu erro, ou não foi possível fazê-lo (por exemplo, falta de espaço ou de imagem). |
| Não testado | O teste não se aplica (dump só com dados, extensão ausente da imagem genérica, versão desconhecida). Não é erro. |

## O que é verificado por tipo

| Backup | Verificação |
| --- | --- |
| Dump PostgreSQL, MySQL, MariaDB, MongoDB | Motor vazio com a imagem do container de origem (por ligação, a imagem oficial da mesma versão); o dump é carregado e as tabelas ou documentos contados. |
| Backup físico (XtraBackup, mariadb-backup, RDB) | Preparado num volume novo; o motor arranca com esses dados. |
| pgBackRest | O backup e o seu WAL são descarregados; o PostgreSQL recupera e arranca. |
| Volume e snapshot do servidor | O arquivo é extraído por inteiro para um volume novo. |
| Container | O arquivo é importado como imagem e lido. |
| Snapshot de stack | Cada arquivo de volume é extraído, um de cada vez. |

Volumes, containers e snapshots de stacks confirmam que o arquivo está completo e legível. Não arrancam a aplicação.

## Isolamento

- `--network none`, sem portas, sem pastas do servidor e sem o socket do Docker; capacidades reduzidas e memória limitada.
- A origem nunca é escrita. Do container de origem só se leem a imagem e o nome do utilizador da base de dados.
- **Exceção:** o pgBackRest guarda os backups num repositório S3. Um primeiro container, numa rede só dele e sem o PostgreSQL
  a correr, descarrega o backup. Se a imagem não tiver o pgBackRest, também o instala pelos repositórios da distribuição. A
  rede é removida e o PostgreSQL arranca depois sem rede.
- As credenciais do repositório seguem por stdin. As mensagens dos motores não são guardadas: ficam só o motivo e o código de
  erro.
- Containers, volumes e redes têm a etiqueta `kaxafirme.helper=restore-test` e são removidos no fim. Os que sobrem de uma
  interrupção são removidos no teste seguinte.

## Custos e limites

O teste lê o backup todo do destino e precisa de espaço para os dados restaurados. Sem espaço para manter a reserva livre, o
teste falha em vez de encher o disco. O tempo limite é de 2 horas; `KXF_RESTORE_TEST_TIMEOUT_SECONDS` altera-o, no backend e no
agente.

Um dump que não se restaura sem intervenção falha no teste, mesmo que o ficheiro esteja íntegro. É o caso de vistas
materializadas que dependem do `search_path`.

## Migração

- Base de dados central: `20261226010000_backup_restore_test`. Agente: feita no primeiro arranque da versão 2.20.0.
- O teste é ligado em todas as regras dos planos ativos e nas regras ativas sem plano. As de planos parados ficam desligadas.
- Um agente anterior ao 2.20.0 continua a fazer backups sem teste; o formulário avisa e desativa a opção.

## Código

O script é um só, `services/server/agent/backup/scripts/restore-test.sh`, usado pelos dois executores. Depois de o alterar,
correr em `services/server`: `node --import tsx scripts/sync-agent-physical-scripts.cjs`.

Testes com Docker real, em `services/server/agent`: `KXF_TEST_RESTORE_DOCKER=1` e `KXF_TEST_PGBACKREST_DOCKER=1`.
`KXF_TEST_MINIO_IMAGE` indica a imagem do MinIO.
