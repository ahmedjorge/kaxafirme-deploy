# Assinatura de binários

O KaxaFirme (KXF) guarda os certificados de assinatura de código num servidor e assina os executáveis
Windows que as compilações dos projetos geram. A chave nunca sai do servidor: a compilação calcula o
resumo Authenticode do ficheiro e envia apenas esse resumo (32 bytes) e o nome do ficheiro.

## Peças

| Peça | Onde | Papel |
| --- | --- | --- |
| Autoridade de assinatura | agente v2 do servidor escolhido, em `/data/signing` | Raiz própria (RSA 4096, 20 anos) e um certificado de assinatura de código por produto (RSA 3072, 397 dias, reemitido sozinho a menos de 30 dias do fim). Ficheiros `0600`. |
| `POST /api/signing/sign` | backend | Decide quem pode assinar que produto, pede a assinatura ao agente e regista cada pedido nos Logs de auditoria (`SIGN`, entidade `signing`): quem, token, produto, ficheiro, SHA-256 do ficheiro, resumo e série do certificado. |
| `kxf sign` (ou `kxf-sign`) | `cli/internal/sign` | Cliente de compilação. Monta a assinatura Authenticode SHA-256 com carimbo de tempo RFC 3161, verifica o ficheiro e falha se algo ficar por assinar. |

A raiz é própria: o Windows só confia nela onde for importada. Os instaladores já importam o `.cer`
que o `kxf-sign --root-out` grava no pacote; noutros computadores, descarregue a raiz em **Definições →
Assinatura**. Para confiança pública sem importação (SmartScreen) continua a ser preciso um certificado
de uma CA pública (`SIGN_PFX`).

## Configurar

1. **Definições → Assinatura**: escolha o servidor que guarda as chaves (precisa de agente v2 ≥ 2.13.0).
2. **Criar autoridade**, uma única vez. A raiz não pode ser substituída sem reinstalar a confiança.
3. Adicione um produto por aplicação (`kaxafirme`, `flowcore`, `flowdocs`, `wharnex-desk`).
4. **Emitir token** no produto. O token tem só a permissão `signing.sign` e só assina esse produto.
5. Instale o cliente na máquina de compilação: `./scripts/bin-tool.sh install cli` (requer Go; já com o `kxf` instalado, `kaxf bin install cli`) instala o `kxf` (alias `kaxf`), que traz `kxf sign`.

## Na compilação

```sh
export KXF_URL=https://kxf.exemplo
export KXF_SIGN_TOKEN=kxf_...
```

Com as duas variáveis definidas, os `sign-windows.sh` do KaxaFirme, FlowCore, FlowDocs e Wharnex usam o
`kxf sign` (ou o `kxf-sign` autónomo); sem elas, assinam como antes com o certificado local.

| Variável | Efeito |
| --- | --- |
| `KXF_SIGN_PRODUCT` | Produto a usar (omissão: o do projeto). |
| `KXF_SIGN_BIN` | Caminho do `kxf-sign` (ou do `kxf`, que então corre `kxf sign`) quando não está no `PATH`. |
| `KXF_SIGN_FALLBACK=local` | Se o KXF estiver inacessível, assina com o certificado local em vez de falhar. Uma recusa (token, produto) falha sempre. |
| `SIGN_TIMESTAMP_URL` | Serviço de carimbo de tempo (`""` desativa). |
| `SIGN_PFX` | Certificado de CA pública: tem prioridade sobre o KXF. |

Sem `KXF_URL`, `kxf sign`, `kxf-sign` e os comandos `kxf bin` usam o backend
KaxaFirme encontrado no Docker local. Não é necessário publicar a porta da API.
Sem `KXF_SIGN_TOKEN`, criam dentro do backend um token de dois minutos, limitado
ao produto e revogado após cada pedido, sem o guardar no projeto nem revelar
segredos. Exige acesso ao socket Docker local e uma conta de administrador ativa;
usa a autoridade e o produto já configurados e mantém os registos de auditoria.
Com `KXF_URL` ou `--url`, o token explícito continua obrigatório. Contextos Docker
remotos e várias instalações locais exigem URL e token explícitos.

Without `KXF_URL`, `kxf sign`, `kxf-sign`, and `kxf bin` use the KaxaFirme backend
discovered on local Docker, even without a published API port. Without a token,
they create a two-minute product-scoped token inside the backend and revoke it
after each request, without persisting credentials or exporting secrets. Local
Docker access and an active administrator account are required. The configured
signing authority and product are used and audit logs remain enabled. Explicit
URLs (`KXF_URL` or `--url`), remote Docker contexts, and multiple local installations
require explicit credentials.

Uso direto:

```sh
kxf sign --product flowcore --root-out dist/config/flowcore-codesign.cer dist/bin/*.exe
kxf sign --product flowcore --verify dist/bin/*.exe
```

Códigos de saída: `0` assinado e verificado, `1` falha ou recusa, `2` argumentos, `3` KXF inacessível.

## API

| Rota | Permissão |
| --- | --- |
| `GET /api/signing`, `PUT /api/signing/server`, `POST /api/signing/root` | `settings.manage` |
| `PUT`/`DELETE /api/signing/products/:slug`, `POST …/rotate`, `POST …/tokens`, `DELETE /api/signing/tokens/:id` | `settings.manage` |
| `GET /api/signing/products/:slug/certificate`, `POST /api/signing/sign` | `signing.sign` |

Um token de API com `signing.sign` e sem produtos (`ApiToken.signingProducts` vazio) assina qualquer
produto; os tokens emitidos em **Definições → Assinatura** ficam sempre limitados a um.

## Cópia de segurança

`/data/signing` vive no volume de dados do agente. Perder `root.key` obriga a criar outra raiz e a
reinstalar a confiança em todos os computadores: inclua o volume nas cópias de segurança do servidor.
