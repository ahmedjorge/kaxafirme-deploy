# Agente Go de backups

O plano de dados dos backups locais foi separado da API. A API NestJS continua responsável por autenticação, agendamento, estado, retenção e storages; o `backup-agent` em Go executa as operações intensivas.

## Responsabilidades

- Criação de TAR de volumes Docker sem iniciar um container auxiliar quando o volume está no diretório Docker padrão.
- Exportação de containers e execução de scripts de dump dentro de containers.
- Compressão Gzip e SHA-256 na mesma passagem pelo fluxo de dados.
- Consultas, criação e remoção controlada de volumes, redes e imagens Docker.
- Cálculo direto do tamanho de volumes sem iniciar containers auxiliares.
- Leitura da memória RAM do host através de `/proc/meminfo` montado como somente leitura.
- Concorrência limitada, cancelamento quando o pedido HTTP termina, métricas e healthcheck.
- Diretório temporário partilhado com o backend; o backend elimina o artefacto após o upload.

O endpoint de criação exige `BACKUP_AGENT_TOKEN`, não é publicado no host e só participa na rede interna `dbnet`. O socket Docker implica privilégios equivalentes aos do daemon; por isso o serviço não deve ser exposto publicamente.

## Fila

O consumidor BullMQ deixou de depender do registo implícito do framework. `BackupQueueConsumerService` cria o consumidor explicitamente e informa no log quando está pronto, quando recebe um job e quando o conclui. A concorrência padrão é 3.

## Compatibilidade e fallback

Volumes, containers e dumps dentro de containers no servidor `local` usam Go. Alvos em servidores SSH e tipos ainda não migrados continuam no executor Node.js. Se o agente não puder ser contactado e `BACKUP_AGENT_FALLBACK_ENABLED=true`, o job continua no executor anterior. Erros reais de geração não são ocultados pelo fallback.

## Operação

- Healthcheck: `GET http://backup-agent:3160/health`
- Métricas internas: `GET http://backup-agent:3160/metrics`
- Concorrência: `BACKUP_AGENT_CONCURRENCY`
- Concorrência da fila: `BACKUP_WORKER_CONCURRENCY`
- Diretório partilhado: `BACKUP_WORK_ROOT`

Para produção, substitua obrigatoriamente o valor de exemplo de `BACKUP_AGENT_TOKEN`.

O código do agente é mantido no submódulo privado `services/backup-agent`, publicado em `BrainsoftGIt/kaxafirme-backup-agent`.
