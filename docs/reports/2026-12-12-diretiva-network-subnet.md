# Diretiva `@network:subnet`

## Alteração

`CHAVE=!@network:subnet:REDE` (Kaxafirme `v1.9.0`) preenche uma variável com as sub-redes, em CIDR, da rede
Compose `REDE` da própria stack. O caso de uso é `AUTH_TRUSTED_PROXY_CIDRS` do FlowCore: o backend só confia nos
cabeçalhos `X-Forwarded-*` de pares dentro desses CIDRs, e o par que vê é o gateway na rede privada `domains` da stack,
cuja sub-rede o Docker atribui ao criar a rede. O operador deixa de a escrever.

## Funcionamento

- Browser: o valor da variável é a própria diretiva; o formulário mostra-a só de leitura, não a pede em «Por configurar»
  e não aplica `@validate` ao texto (`kind: 'network'`, `resolve-basic.ts`, `rules/form.ts`).
- Servidor: `networkSubnetScript` (`stacks/network-subnet.ts`) corre nos dois scripts de deploy, depois de gravar o
  ficheiro de ambiente. Para cada `"@network:subnet:NOME"` inspeciona `<projeto>_<NOME>`, cria a rede com as etiquetas
  `com.docker.compose.project` e `com.docker.compose.network` se faltar, e substitui a diretiva pelas sub-redes.
- A stack guarda a diretiva, não o CIDR; cada atualização volta a resolvê-la.

## Evidência e limites

- Verificado com Docker 29 e Compose 5.6: uma rede criada antes com as etiquetas é adotada pelo `docker compose up --no-start`,
  `up -d` e `down` sem mudar de ID nem de sub-rede. O script também correu contra o Docker real e substituiu o valor.
- Testes: `network.test.ts` (parser, resolver, formulário) e `network-subnet.spec.ts` (script com um `docker` simulado:
  rede existente, rede em falta e ficheiro sem a diretiva). `make check-i18n` passa.
- Limites: só redes bridge sem opções próprias; a rede é nomeada pela chave do Compose (`name:` explícito e `external` não
  são suportados); redes `internal` ou com `ipam` ficam fora. Não foi testado um deploy completo de uma stack real pelo
  Kaxafirme em produção.
