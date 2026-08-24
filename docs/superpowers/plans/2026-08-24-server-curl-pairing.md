# Server curl-pipe-sh Pairing Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox syntax for tracking.

**Goal:** Add secure one-time SSH server pairing through a local curl-pipe-sh bootstrap command while retaining manual and local-Docker creation.

**Architecture:** ServerPairingsModule owns transient encrypted key material and token state. Public script/completion routes are token-authorized; creation/status remain authenticated and owner-bound. The frontend changes new-server creation into a mode picker and polls pairing state, while editing remains the current manual form.

**Tech Stack:** NestJS 11, Prisma/PostgreSQL, TypeScript/node:test, React 19, TanStack Query, Vite, Tailwind/shadcn-ui.

**Spec:** docs/superpowers/specs/2026-08-24-server-curl-pairing-design.md

## Global Constraints

- Generate an ED25519 keypair per pairing; persist only the encrypted private key and public key.
- Persist only SHA-256 of a random URL-safe token; it expires after exactly 15 minutes and is single-use.
- Installer uses POSIX sh on Linux/macOS and checks curl, ssh and ssh-keygen.
- Password data never crosses the application boundary. SSH auth and host fingerprint confirmation remain local.
- No Server after failed SSH. Missing Docker is a safe warning; Docker success starts discovery.
- Never return/audit token, token hash, SSH keys, public key, password or equivalent secret fields.
- Editing stays manual. Local Docker stays immediate.

---

## File structure

- services/server/prisma/schema.prisma and a migration: pairing state/owner relation.
- services/server/src/modules/server-pairings: DTOs, script renderer, controller/service/module and tests.
- services/server/src/modules/audit-logs: secret redaction.
- services/app/src/hooks/use-server-pairings-data.ts: typed creation/status polling.
- services/app/src/components/ServerDialog.tsx: mode picker/pairing UI.
- services/app/src/pages/Servers.tsx: wire hook to dialog.
- services/app/src/lib/i18n: translated copy.

### Task 1: Persist pending pairings

**Files:**
- Modify: services/server/prisma/schema.prisma
- Create: services/server/prisma/migrations/20260824120000_add_server_pairings/migration.sql
- Create: services/server/src/modules/server-pairings/server-pairings.module.ts
- Modify: services/server/src/app.module.ts
- Test: services/server/src/modules/server-pairings/server-pairings.service.spec.ts

**Interfaces:**
- Produces Prisma ServerPairing: id, name, tokenHash, privateKeyEncrypted, publicKey, ownerUserId, expiresAt, nullable consumedAt/serverId/completionHost/completionUsername/completionSshPort.
- User receives serverPairings relation. AppModule imports ServerPairingsModule.

- [ ] **Step 1: Write the failing persistence test**

~~~ts
it('stores a 15-minute token hash and encrypted private key', async () => {
  const result = await service.create(' Servidor ', OWNER, API_URL);
  const token = result.command.match(/server-pairings\/([^/]+)\/install\.sh/)?.[1];
  assert.equal(createdData?.tokenHash, createHash('sha256').update(token).digest('hex'));
  assert.match(String(createdData?.privateKeyEncrypted), /^enc:v1:/);
  assert.ok((createdData?.expiresAt as Date).getTime() >= before + 899000);
});
~~~

- [ ] **Step 2: Verify RED**

Run in services/server: pnpm test src/modules/server-pairings/server-pairings.service.spec.ts

Expected: FAIL because model/service do not exist.

- [ ] **Step 3: Implement migration/module**

~~~prisma
model ServerPairing {
  id String @id @default(cuid())
  name String
  tokenHash String @unique
  privateKeyEncrypted String
  publicKey String
  ownerUserId String
  owner User @relation(fields: [ownerUserId], references: [id], onDelete: Cascade)
  expiresAt DateTime
  consumedAt DateTime?
  serverId String? @unique
  completionHost String?
  completionUsername String?
  completionSshPort Int?
  createdAt DateTime @default(now())
  updatedAt DateTime @updatedAt
  @@index([ownerUserId])
  @@index([expiresAt])
}
~~~

Add equivalent SQL, add the User relation, generate Prisma client and register the module.

- [ ] **Step 4: Verify GREEN**

Run in services/server: pnpm prisma:generate followed by pnpm test src/modules/server-pairings/server-pairings.service.spec.ts

Expected: persistence test PASS.

- [ ] **Step 5: Commit**

Stage the schema, migration, app module and pairing module. Commit message: feat: persist pending server pairings.

### Task 2: Render safe POSIX installer

**Files:**
- Create: services/server/src/modules/server-pairings/pairing-script.ts
- Test: services/server/src/modules/server-pairings/pairing-script.spec.ts

**Interfaces:**
- Produces renderPairingScript with publicKey and completionUrl input and a string output.
- ServerPairingsService consumes it when serving install.sh.

- [ ] **Step 1: Write failing script tests**

~~~ts
assert.match(sshArgs, /-p\n2222\ndeploy@server\.example\.com\n/);
assert.match(sshArgs, /authorized_keys/);
assert.match(curlArgs, /--data-urlencode\nhost=server\.example\.com/);
assert.doesNotMatch(sshArgs + curlArgs + stderr, /password|senha/i);
~~~

Add a blank-port run expecting port 22 and a missing-prerequisite run expecting non-zero exit and prerequisite name.

- [ ] **Step 2: Verify RED**

Run in services/server: pnpm test src/modules/server-pairings/pairing-script.spec.ts

Expected: FAIL because the renderer is absent.

- [ ] **Step 3: Implement renderer**

Use a static POSIX script. Check command availability; read host/user/port from dev-tty (allow KAXAFIRME_TTY for tests); default blank port to 22 and reject non-numeric/range-invalid ports. Use SSH with port/destination as separate arguments. Remote command creates authorized_keys with secure permissions and appends the server public key idempotently. Curl submits only host, username, sshPort using data-urlencode. Shell-quote public key and completion URL; interactive values must never be interpolated into remote shell code.

- [ ] **Step 4: Verify GREEN**

Run in services/server: pnpm test src/modules/server-pairings/pairing-script.spec.ts

Expected: POSIX run PASS; captures omit password/senha.

- [ ] **Step 5: Commit**

Stage renderer/tests. Commit message: feat: add safe server pairing installer script.

### Task 3: Secure API, completion, redaction

**Files:**
- Create: services/server/src/modules/server-pairings/dto/create-server-pairing.dto.ts
- Create: services/server/src/modules/server-pairings/dto/complete-server-pairing.dto.ts
- Create: services/server/src/modules/server-pairings/server-pairings.service.ts
- Create: services/server/src/modules/server-pairings/server-pairings.controller.ts
- Modify: services/server/src/modules/server-pairings/server-pairings.module.ts
- Modify: services/server/src/modules/audit-logs/audit-log.interceptor.ts
- Modify: services/server/src/modules/audit-logs/audit-exception.filter.ts
- Test: services/server/src/modules/server-pairings/server-pairings.service.spec.ts

**Interfaces:**
- create(name, owner, apiBaseUrl) returns id/status/expiresAt/command.
- getStatus(id, owner) returns only SafePairingStatus.
- getInstallScript(token, apiBaseUrl) returns string.
- complete(token, dto) returns status/serverId/message/docker.

- [ ] **Step 1: Extend failing behavior tests**

~~~ts
await assert.rejects(() => service.getStatus('pairing-1', OWNER), NotFoundException);
await assert.rejects(() => service.getInstallScript('expired-token', API_URL), GoneException);
assert.equal(result.status, 'failed');
assert.equal(createCalls, 0);
assert.equal(consumeCalls, 0);
assert.equal(result.docker.ok, false);
assert.equal(syncCalls, 0);
~~~

Also add 0/65536/decimal port, blank host/user, concurrent completion and recursive redaction tests for token/key/password field names.

- [ ] **Step 2: Verify RED**

Run in services/server: pnpm test src/modules/server-pairings/server-pairings.service.spec.ts

Expected: FAIL for missing methods/routes or incorrect security behavior.

- [ ] **Step 3: Implement service/controller**

Use a 32-byte random base64url token and SHA-256 hash. Generate ED25519 material, encrypt private key before persistence. Authenticated POST and status GET require SERVERS_MANAGE and owner scope. Public install script GET and completion POST use Public decorator, hash lookup, pending/unexpired checks, no-store, script MIME type and form DTO validation.

Completion decrypts only in memory, runs SSH whoami then Docker version. SSH failure returns a redacted failed result without create/consume. SSH success creates Server and conditionally consumes pairing in one transaction; reject transaction when conditional update count is zero. Trigger ServersService.sync after commit only for Docker success. Audit only safe identifiers/outcome/coordinates and sanitize audit interceptor/filter metadata.

- [ ] **Step 4: Verify GREEN**

Run in services/server: pnpm test src/modules/server-pairings/server-pairings.service.spec.ts then pnpm lint

Expected: tests/lint PASS.

- [ ] **Step 5: Commit**

Stage pairing module/audit code. Commit message: feat: complete server SSH pairings securely.

### Task 4: Frontend pairing data hook

**Files:**
- Create: services/app/src/hooks/use-server-pairings-data.ts
- Test: services/app/src/hooks/use-server-pairings-data.test.ts
- Modify: services/app/src/lib/api-client.ts only if a helper is actually needed

**Interfaces:**
- useServerPairingsData returns createPairing, getPairingStatus, isCreatingPairing.
- Response type exposes only id/status/expiresAt/command/serverId/docker/message.

- [ ] **Step 1: Write failing hook tests**

~~~ts
expect(requestBody).toEqual({ name: 'Produção' });
expect(serializedRequest).not.toMatch(/sshKey|password|senha/i);
expect(fetch).toHaveBeenCalledWith(expect.stringContaining('/server-pairings'), expect.objectContaining({ method: 'POST' }));
~~~

- [ ] **Step 2: Verify RED**

Run the project’s existing focused frontend test command. If none exists, inspect test conventions before adding a test runner.

Expected: FAIL because the hook is absent.

- [ ] **Step 3: Implement hook**

Use apiRequest/React Query. Poll only while pending and unexpired; stop for completed, failed, consumed or expired. Invalidate servers after completion. Keep command out of global stores/error reporters/operation logs.

- [ ] **Step 4: Verify GREEN**

Run the selected focused test command.

Expected: test PASS.

- [ ] **Step 5: Commit**

Stage hook/test/API helper. Commit message: feat: add server pairing client state.

### Task 5: Three-mode dialog

**Files:**
- Modify: services/app/src/components/ServerDialog.tsx
- Modify: services/app/src/pages/Servers.tsx
- Modify: services/app/src/hooks/use-servers-data.ts
- Modify: services/app/src/lib/i18n/pt-PT.ts
- Modify: services/app/src/lib/i18n/en-US.ts
- Test: services/app/src/components/ServerDialog.test.tsx

**Interfaces:**
- New-server mode is local, pairing or manual; edit forces manual.
- Dialog receives pairing callbacks beside existing manual callbacks.

- [ ] **Step 1: Write failing UI tests**

~~~tsx
render(<ServerDialog open onOpenChange={vi.fn()} onCreatePairing={createPairing} />);
expect(screen.getByRole('button', { name: /Docker local/i })).toBeVisible();
expect(screen.getByRole('button', { name: /curl \| sh/i })).toBeVisible();
expect(screen.getByRole('button', { name: /Manual/i })).toBeVisible();
~~~

Also cover generated command copy, edit/manual fields, local post local/local/22, manual-key requirement, Docker success, Docker warning, retry-until-expiry error.

- [ ] **Step 2: Verify RED**

Run selected focused frontend test command.

Expected: FAIL because cards/callbacks are absent.

- [ ] **Step 3: Implement dialog/page integration**

For new servers replace switch with three keyboard-accessible large cards using HardDrive, Terminal and Key. Reuse existing fields as manual section. Pairing asks name, creates/render readonly copyable command, shows expiry/polling and safe results. Keep editing manual. Connect Servers page to hook and use existing PT/EN i18n conventions.

- [ ] **Step 4: Verify GREEN**

Run focused UI tests, then in services/app run pnpm i18n:check.

Expected: tests/i18n PASS.

- [ ] **Step 5: Commit**

Stage dialog/page/hooks/translations/tests. Commit message: feat: add server pairing creation flow.

### Task 6: Full verification

**Files:**
- Modify only Task 1-5 files if a command demonstrates a defect.

- [ ] **Step 1: Backend quality suite**

Run in services/server: pnpm prisma:generate, pnpm lint, pnpm test, pnpm build.

Expected: all PASS.

- [ ] **Step 2: Frontend quality suite**

Run in services/app: pnpm lint, pnpm i18n:check, pnpm build.

Expected: all PASS.

- [ ] **Step 3: Inspect secret boundaries**

Run ripgrep for tokenHash/privateKeyEncrypted/sshKey/password/senha across pairing backend and dialog/hook frontend.

Expected: uses limited to encrypted persistence, validation, shell setup or redaction tests; none in serializers, telemetry or audit metadata.

- [ ] **Step 4: Report evidence**

Report exact quality results and unrelated pre-existing failures.

- [ ] **Step 5: Commit verification fixes if needed**

Stage only changed pairing files. Commit message: fix: verify server pairing flow.

