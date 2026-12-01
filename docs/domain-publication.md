# Integrações e publicação de domínios

Em **Definições → Integrações**, a lista reúne contas Git/Docker Hub, Portainer,
Nginx UI e Bindnet. **Adicionar integração** abre o formulário; cada ligação pode
ser testada e removida. Nginx UI e Bindnet permitem substituir credenciais sem
revelar as anteriores. Os segredos são cifrados no banco.

O **Ambiente da instalação** é uma definição explícita no banco, independente de
NODE_ENV. O padrão é Produção. Selecione Desenvolvimento para habilitar Bindnet
no servidor Docker `local`. O serviço Bindnet continua visível no formulário,
com uma explicação quando não está disponível. Teste e Produção não oferecem
Bindnet SSL. A integração Nginx UI está disponível para servidores locais e remotos.
O Nginx configurado precisa conseguir resolver os aliases da `wnet` desse servidor;
um Nginx local não resolve automaticamente a rede Docker de um servidor remoto.

## Configuração

- **Nginx UI**: URL da API, utilizador e senha. O KaxaFirme obtém a chave pública temporária, cifra as credenciais com RSA-PKCS1 e troca-as por uma sessão da API. A senha é guardada cifrada. Contas que exigem OTP precisam de autenticação interativa; o login automático apenas com utilizador/senha segue o mesmo contrato usado pelo Bindnet. A ligação é testada por consulta de sites.
- **Bindnet**: URL e token emitido em **Bindnet → Integrações**. Cada token é mostrado
  uma vez; podem existir vários tokens com revogação individual. Não use a chave Nginx no campo Bindnet.
- Alterar a URL Nginx com publicações associadas exige primeiro remover essas
  publicações, para não deixar sites órfãos na instância anterior.

## Publicação

Na listagem de containers em Recursos e nos detalhes da stack, **Publicar domínios**
fica no menu de ações/contexto do serviço e está disponível para containers com porta TCP exposta e ligação à `wnet`.
O backend confirma novamente os dados diretamente no Docker antes de publicar.
Escolha nome da configuração, vários domínios, alias da wnet e porta de upstream.

| Modo | Emissor/gestor |
| --- | --- |
| Sem SSL | Nginx UI publica HTTP |
| Let's Encrypt | Nginx UI emite por ACME HTTP-01 e mantém renovação automática |
| Bindnet SSL | CA Bindnet emite; KaxaFirme importa o material no Nginx UI |
| Autoassinado | O próprio Nginx UI gera e regista o certificado |

HTTPS permite obrigar redirecionamento HTTP 308. A rota ACME no servidor HTTP
continua disponível mesmo com redirecionamento. Let's Encrypt requer DNS público,
porta 80 alcançável e conta ACME configurada no Nginx UI. O certificado autoassinado
não se torna confiável automaticamente nos clientes; Bindnet depende da confiança
na sua CA local. A renovação/reemissão de certificados Bindnet é gerida no Bindnet.

Todos os proxies usam variável `$upstream_frontend`, resolvedor Docker
`127.0.0.11 valid=10s ipv6=off` e timeout de 5s. A indisponibilidade do upstream
não provoca resolução DNS durante a leitura global das configurações. Há suporte
para WebSocket, cabeçalhos de proxy, limites de corpo e timeouts de ligação.

A publicação é assíncrona e tem estado persistido. Falhas mostram a causa e permitem
retomar. A operação tenta repor a configuração anterior em caso de erro. Nomes/sites
externos não são sobrescritos. Publicações interrompidas há mais de 15 minutos
passam a falhadas ao serem consultadas e podem ser retomadas. O badge de domínios
aparece apenas quando há publicação concluída e lista todos os domínios e esquemas.
A remoção desativa e elimina o site; os certificados ficam disponíveis para gestão
no Nginx UI/Bindnet, sem revogação implícita.

Uma publicação concluída ou falhada pode ser editada sem criar um segundo registo.
O nome da configuração e o container permanecem fixos; domínios, upstream, SSL,
redirecionamento HTTPS e opções Nginx podem ser atualizados. A configuração anterior
é reposta se a atualização falhar. Publicações em curso não podem ser editadas.

## API KaxaFirme

- GET `/edge-integrations`; POST `/edge-integrations/:serverId`
- POST `/edge-integrations/:serverId/:type/test`; DELETE `/edge-integrations/:serverId/:type`
- GET/PATCH `/application-environment`
- GET `/resources/containers/:serverId/:container/publication-target`
- GET `/domain-publications/:serverId?container=...`
- POST `/domain-publications/:serverId/:container`
- PATCH `/domain-publications/:id`
- POST `/domain-publications/retry/:id`; DELETE `/domain-publications/:id`

Leitura exige `servers.view`, publicação exige `servers.manage` e configuração
exige `settings.manage`, sempre com acesso ao servidor associado.

## Tokens de API do KaxaFirme

**Definições → Tokens de API** permite emitir um token com nome, permissões e
validade de 1 a 365 dias, consultar último uso e revogar. O valor completo só é
mostrado na emissão; guarda-se apenas o hash SHA-256. Use `Authorization: Bearer
kxf_...`. GET/POST `/api-tokens` e DELETE `/api-tokens/:id` exigem sessão interativa
e `settings.manage`. Cada utilizador gere os próprios tokens. Tokens nunca podem
emitir outros tokens. O escopo é intersectado com as permissões atuais do titular;
revogação, expiração e estado da conta são verificados em cada pedido. Endpoints
restritos exclusivamente a papéis administrativos exigem sessão interativa.

## Instalação

Aplicar as migrations Prisma do backend KaxaFirme antes de usar a funcionalidade:
`npm run prisma:deploy` com o DATABASE_URL da instalação. Depois atualizar backend
e frontend dos dois produtos. No Bindnet, aplicar também a migration `integration_tokens`; ela preserva a chave única anterior como token legado. A implementação usa os contratos do Nginx UI 2.4.0.

## Deteção de segredos em commits

Os formatos completos são `bnet_[A-Za-z0-9_-]{43}` e `kxf_[A-Za-z0-9_-]{43}`.
Os repositórios incluem `.gitleaks.toml` e o hook `.githooks/pre-commit`, que
inspeciona os blobs preparados no índice e bloqueia tokens completos sem os
imprimir. O hook está habilitado nestes checkouts; num clone novo, execute
`git config core.hooksPath .githooks` (incluindo cada submódulo).
`python3 .githooks/check-secrets.py --all` verifica todo o índice.

Git não reconhece segredos por si. Para proteção de push no GitHub, configurar
os mesmos padrões em Secret Scanning/Custom Patterns, conforme a disponibilidade
na conta. Os prefixos não fazem parte automaticamente do catálogo de fornecedores.

## Confiança HTTPS das APIs

As integrações Nginx UI e Bindnet aceitam um certificado público CA em PEM.
É guardado por integração e usado apenas nas ligações HTTPS dessa API, incluindo
WebSocket ACME. A verificação TLS não é desativada. Para o Bindnet, o certificado
público pode ser obtido em `/api/mesh/ca`. Um erro de confiança HTTPS exige
configurar a CA correta; não se deve inserir a chave privada neste campo.
