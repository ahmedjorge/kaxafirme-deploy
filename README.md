# kaxafirme-deploy

Plataforma de backup e restore para stacks Docker, bancos de dados e snapshots de servidores. O projeto combina uma API NestJS, frontend React/Vite, PostgreSQL, Redis/BullMQ e armazenamento S3/MinIO.

## Estrutura

- `services/server`: API NestJS, Prisma, workers BullMQ e execução de backup/restore.
- `services/app`: frontend React/Vite.
- `bin`: utilitários de compose, publicação e operações remotas.
- `deployment`: manifests de compose usados no deploy.

## Requisitos

- Node.js 22+
- npm
- Docker e Docker Compose
- PostgreSQL e Redis quando executar a API fora do Docker

## Configuração

Copie o exemplo de ambiente e ajuste os segredos:

```bash
cp .env.example .env
```

Variáveis importantes do backend:

- `DATABASE_URL`: conexão PostgreSQL usada pelo Prisma.
- `REDIS_HOST` e `REDIS_PORT`: fila BullMQ.
- `JWT_SECRET`: segredo para assinatura dos tokens.
- `ENCRYPTION_KEY`: chave hexadecimal de 64 caracteres para criptografia de segredos.
- `FRONTEND_URL`: origem CORS permitida.

Variáveis do frontend:

- `VITE_DATA_MODE=api` para usar a API real.
- `VITE_API_BASE_URL=/api` quando usar o proxy do Vite ou o Nginx empacotado.

## Executar com Docker

```bash
docker compose up --build
```

Serviços principais:

- Frontend: `http://localhost:8080`
- API: `http://127.0.0.1:3000/api`
- MinIO console: `http://localhost:9001`

Credenciais seed:

- Admin: `admin@backupmaster.local` ou `admin`
- Senha padrão: valor de `SEED_ADMIN_PASSWORD`, ou `admin` se não definido
- Viewer demo: `viewer@backupmaster.local`

Em ambientes reais, defina `SEED_ADMIN_PASSWORD` antes de rodar o seed e troque a senha inicial após o primeiro login.

## Backend

```bash
cd services/server
npm install
npm run prisma:generate
npm run prisma:migrate
npm run prisma:seed
npm run start:dev
```

Scripts úteis:

- `npm run build`: compila a API.
- `npm run test`: executa testes `node:test` em `src/**/*.spec.ts`.
- `npm run lint`: executa ESLint.
- `npm run prisma:deploy`: aplica migrations em ambiente de deploy.

Endpoints principais:

- `POST /api/auth/login`
- `GET /api/auth/me`
- `GET /api/servers`
- `POST /api/servers/:id/sync`
- `GET /api/targets`
- `POST /api/jobs/enqueue`
- `GET /api/backups`
- `POST /api/backups/:id/restore`
- `GET /api/audit-logs`
- `GET /api/health`

## Frontend

```bash
cd services/app
npm install
npm run dev
```

O modo `mock` usa dados locais para prototipagem. O modo `api` consome o backend real e requer login.

## Funcionalidades atuais

- Autenticação JWT e RBAC para rotas administrativas.
- CRUD de servidores, storages, targets, stacks, contas Docker Hub e usuários.
- Descoberta remota via SSH de containers, stacks Compose e volumes.
- Agendamento e execução de backups via BullMQ.
- Backups remotos de `docker`, `container`, `postgres`, `mysql` e `server_snapshot`.
- Restore de `docker`, `postgres`, `mysql` e `server_snapshot`.
- Replicação para storages configurados.
- Audit logs para ações mutáveis da API.

## Limitações conhecidas

- MongoDB ainda não está implementado no fluxo operacional.
- Restore de containers Docker ainda depende da cobertura existente do serviço de restore e deve ser validado em ambiente real antes de produção.
- Rate limiting, CSRF protection, métricas Prometheus e notificações por email ainda não estão implementados.
- A documentação OpenAPI/Swagger ainda não foi adicionada.
