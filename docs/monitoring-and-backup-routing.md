# Monitorização e organização dos backups

## Buckets e grupos de volumes

Cada target de backup pode definir:

- `bucketName`: bucket S3/MinIO exclusivo. Se não for preenchido, continua a usar o bucket configurado no storage.
- `volumeGroup`: pasta dentro do bucket, por exemplo `erp/bases-de-dados`. Se não for preenchida, usa o ID do target para manter compatibilidade.

O backend cria automaticamente o bucket quando as credenciais do storage têm essa permissão. O bucket e a chave usados são gravados em cada réplica, portanto downloads, restores e retenção continuam a funcionar mesmo depois de a configuração do target mudar.

## Saúde de servidores e stacks

O backend verifica periodicamente os servidores por SSH (ou diretamente para o host `local`) e recolhe:

- memória total, usada, disponível e percentagem de uso;
- ocupação do disco do host (e do volume Docker local);
- estado dos containers de cada stack gerida;
- containers ausentes, parados ou marcados como `unhealthy`.

As leituras aparecem no dashboard. A API também disponibiliza:

- `GET /api/monitoring`: resumo atual;
- `POST /api/monitoring/check`: força uma verificação imediata.

## Alertas por grupo

Em **Users → Groups → Editar Group**, defina os emails e os números que devem participar no grupo WhatsApp de alertas. Cada grupo tem destinatários e uma instância WhatsApp separados. Depois de guardar os contactos, crie e emparelhe a instância na própria edição do grupo; a aplicação cria/sincroniza uma única conversa e envia cada alerta uma vez para esse grupo. Erros gerais da aplicação e recursos sem grupo usam a configuração central em **Definições → Alertas**.

Configure os destinatários globais e a conversa central na aplicação, em **Definições → Alertas**. Configure a chave única Evolution e o transporte de email no `.env`:

```dotenv
MONITORING_ENABLED=true
MONITORING_INTERVAL_SECONDS=60
MONITORING_MEMORY_ALERT_PERCENT=90
MONITORING_DISK_ALERT_PERCENT=90
WHATSAPP_API_KEY=chave-da-api
SMTP_HOST=smtp.example.com
SMTP_PORT=587
SMTP_SECURE=false
SMTP_USER=alerts@example.com
SMTP_PASSWORD=change-me
SMTP_FROM=KaxaFirme <alerts@example.com>
```

São enviados emails e mensagens WhatsApp quando a KaxaFirme perde acesso a um servidor, um container ativo para/desaparece, uma stack fica sem saúde, RAM/disco ultrapassam os limites, um backup falha ou a aplicação regista um erro interno. O serviço também avisa quando servidores, stacks, RAM ou disco recuperam; os alertas são enviados na mudança de estado para evitar repetir a mesma mensagem em todos os ciclos.

## Histórico de erros

A página **Erros** mostra os registos paginados de erros da API e do navegador, monitorização, backups e entrega de notificações. Pode pesquisar, filtrar por severidade/categoria e abrir cada registo para consultar o contexto e stack trace. A API está disponível em `GET /api/system-errors` e os registos ficam guardados na base de dados para análise posterior.
