# Monitorização e organização dos backups

## Buckets e grupos de volumes

Cada target de backup pode definir:

- `bucketName`: bucket S3/MinIO exclusivo. Se não for preenchido, continua a usar o bucket configurado no storage.
- `volumeGroup`: pasta dentro do bucket, por exemplo `erp/bases-de-dados`. Se não for preenchida, usa o ID do target para manter compatibilidade.

O backend cria automaticamente o bucket quando as credenciais do storage têm essa permissão. O bucket e a chave usados são gravados em cada réplica, portanto downloads, restores e retenção continuam a funcionar mesmo depois de a configuração do target mudar.

## Saúde de servidores e stacks

O backend verifica periodicamente os servidores por SSH (ou diretamente para o host `local`) e recolhe:

- memória total, usada, disponível e percentagem de uso;
- estado dos containers de cada stack gerida;
- containers ausentes, parados ou marcados como `unhealthy`.

As leituras aparecem no dashboard. A API também disponibiliza:

- `GET /api/monitoring`: resumo atual;
- `POST /api/monitoring/check`: força uma verificação imediata.

## Alertas por e-mail

Configure no `.env`:

```dotenv
MONITORING_ENABLED=true
MONITORING_INTERVAL_SECONDS=60
MONITORING_MEMORY_ALERT_PERCENT=90
MONITORING_ALERT_EMAILS=ops@example.com,admin@example.com
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_SECURE=false
SMTP_USER=alerts@example.com
SMTP_PASSWORD=change-me
SMTP_FROM=KaxaFirme <alerts@example.com>
```

São enviados alertas quando um servidor fica offline, uma stack passa a problemática ou a memória cruza o limite configurado. O serviço evita repetir o mesmo alerta em todos os ciclos e informa quando um servidor recupera.
