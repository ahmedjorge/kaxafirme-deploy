# Norma de templates de ambientes

O contrato normativo de `.env.template` suportado pelo engine do Kaxafirme está nos guias
versionados que o frontend publica para download:

- [Português (pt-PT)](../services/app/public/docs/env-template.pt-PT.md).
- [English (en-US)](../services/app/public/docs/env-template.en-US.md).

Estes ficheiros são a fonte dos downloads e devem permanecer alinhados com o parser, o resolver
e o formulário. Não criar uma segunda cópia do contrato apenas para servir o download.
O assistente de criação de stack oferece «Descarregar normas do .env.template» junto a
«Carregar .env.template», no passo de variáveis; a ligação segue o idioma ativo da interface.

A página **Documentação** (`/documentation`) lê estes mesmos ficheiros, apresenta-os formatados
e oferece o download no idioma em leitura. O registo dos documentos publicados é
`services/app/src/lib/docs-library.ts`: um novo documento precisa dos ficheiros `pt-PT` e `en-US`
em `services/app/public/docs/`, de uma entrada no registo e do título e descrição nos dois
catálogos i18n. O caminho da página não é `/docs`, que é a pasta estática dos ficheiros.

## Protocolo de manutenção

1. Novas diretivas alteram o parser/resolver e o formulário na mesma entrega, com tipos explícitos,
   limites de custo e mensagens de erro em português e inglês. Conteúdo não é executado como shell.
2. Testar parsing válido/inválido, limites, defaults, preservação/forçar substituição e serialização.
   Escolhas múltiplas usam CSV na ordem das opções, aceites apenas por consumidores compatíveis.
3. Validar seleções antes de avançar e no envio final. Não descartar valores existentes fora da
   lista em silêncio; apresentar o valor e exigir correção. Não permitir remover entradas do template.
4. Atualizar ambos os guias, os catálogos i18n e o README. As opções técnicas são valores exatos
   e não são traduzidas. O download é estático, sem acesso a credenciais ou configurações privadas.
5. Testar componentes, percurso do wizard, exemplos dos guias e assets no build; executar
   `make check-i18n`, typecheck, lint focado e build do frontend. Não modificar schema ou autorização
   de stacks por causa de uma diretiva de formulário.
6. Incrementar `VERSION` no formato de três componentes já usado pelo Kaxafirme: funcionalidade
   compatível aumenta o componente intermédio e repõe o último a zero. Reler antes de escrever.
   Registar evidências e limites em `docs/reports/`.

O contrato de API das variáveis de ambiente continua a aceitar strings; os seletores guiam a
configuração no browser e não substituem validação de runtime, permissões de stacks ou tenants.

7. O `kxf env resolve` (v1.15.0) usa o mesmo motor e formulário, embutidos no binário: depois de os alterar, correr
   `make env-resolver` e incluir `cli/internal/envui/ui` na entrega. Uma diretiva resolvida no servidor (como
   `@network:subnet`) precisa do equivalente local em `cli/internal/envui/tools.go`. Ver [env-resolve.md](env-resolve.md).

## Inventário do próprio Kaxafirme e metadados

[`.env.template`](../.env.template) é o inventário público canónico do próprio Kaxafirme,
com as variáveis obtidas do exemplo removido e das chaves de `.env.main`, sem copiar segredos.
O exemplo estático da raiz foi substituído pelo template; `.env.main` permanece privado.
Descrições de todas as variáveis e opções são PT/EN; grupos, formatos, condições e campos
opcionais devem refletir os consumidores reais. A chave de cifragem é hexadecimal de 64
caracteres e a chave de acesso S3 gerada tem 20 caracteres, conforme o contrato existente.

`CENTRIFUGO_CLIENT_ALLOWED_ORIGINS` tem por padrão `FRONTEND_URL` através de `@interpolate`,
pelo que o formulário pede apenas a origem pública; o operador pode acrescentar outras origens.

@describe não tem aliases. Metadados ficam em comentários e não alteram os valores.
@reference acompanha a origem e herda a ocultação de segredo; @keypair gera/preserva as duas
metades RSA em conjunto. Condições não apagam valores ocultos nem substituem autorização.
@interpolate (v1.3.0) compõe um valor padrão editável a partir de outras variáveis, sem shell
nem `${VAR}`: segue as origens enquanto for igual ao valor calculado, preserva o que o operador
escrever e herda a ocultação de qualquer origem secreta. Valores derivados vazios por falta de
uma origem que já está a ser pedida não entram em «Por configurar». O código vive em
`services/app/src/lib/env-template/interpolate.ts` e `rules/values.ts` (`changeTemplateValue`).
Com `!@interpolate`, o valor é recalculado ao resolver o template, mas continua editável; a
atualização de uma stack oferece o valor anteriormente guardado para ser mantido se o operador
descartar o valor novo. O campo não fica bloqueado. Desde v1.6.0 o servidor guarda em
`Stack.envHistoryJson` os valores que cada variável tinha antes de cada atualização (até 10, mais
recente primeiro; `services/server/src/modules/stacks/env-history.ts`) e o formulário oferece-os
em «Valores anteriores».
Na atualização de uma stack Git, o template e os ficheiros de `!@file:` são lidos da ponta atual da
branch: o clone temporário do backend é atualizado em cada leitura e o passo «Atualização» faz Git
pull sempre que a caixa Git está marcada (v1.6.1).
Com `promote.yml` no projeto, `stages` desse ficheiro tornam `STAGE` uma escolha obrigatória
(`readPromoteStages` no servidor, `applyPromoteStages` no formulário; v1.7.0).
No deploy de uma stack Git (v1.9.1), o `project` do `promote.yml` é aplicado a `PROJECT`, como a `VERSION`
vem do ficheiro `VERSION`: o `bin/promote` publica as imagens como `<project>-<serviço>-<stage>-<versão>`, e um
`PROJECT` diferente guardado na stack pedia tags nunca publicadas (`manifest unknown`). Só muda uma linha
`PROJECT=` já presente; sem `promote.yml` ou sem `project` válido nada muda (`promoteProjectScript` em
`services/server/src/modules/stacks/promote-project.ts`). Quando o pull de uma imagem falha, o log do deploy
acrescenta uma pista fixa (`IMAGE_PULL_HINT`) para conferir a publicação e PROJECT/STAGE/VERSION.
@immutable (v1.4.0) marca, em comentário, uma variável que não deve mudar depois de definida. O
formulário mostra-a fechada quando tem valor e só a deixa alterar, ou gerar de novo, depois de o
operador a abrir, com um aviso. Não altera a resolução e é recusada em variáveis com `!`. O código
vive em `rules/parse.ts` e `services/app/src/components/EnvTemplateImmutable.tsx`. Usar apenas no
que parte dados ou acessos ao mudar (credenciais de inicialização, chaves de cifragem, nomes).
`# @shared CHAVE serviço:campo` (v1.16.0) diz que credencial de um serviço de infraestrutura uma variável leva, para o
deploy a trocar quando a stack usa um serviço partilhado. Lida em dois sítios que têm de aceitar o mesmo: o servidor
(`services/server/src/modules/shared-services/infra-services.ts`) e o formulário (`rules/parse.ts`). Não altera a
resolução. Ver [shared-services.md](shared-services.md).
Antes de marcar uma variável com `@ask`, aplicar a ordem de escolha «Valores padrão» dos guias.
Ao alterar este contrato, atualizar os dois guias públicos e os testes de exemplos, parser,
resolução e formulário. O suporte de metadados corresponde a v1.2.0, o de `@interpolate` a v1.3.0, o de `@immutable` a v1.4.0 a interpolação forçada editável a v1.5.0 e o histórico de valores anteriores a v1.6.0.
`{{CHAVE|host}}` em `@interpolate` (v1.12.0) extrai o nome de anfitrião de uma URL (ou de um anfitrião sem esquema) e deixa o valor vazio se for inválido; só existe no formulário (`services/app/src/lib/env-template/interpolate.ts`), o servidor recebe o valor já calculado. Serve para derivar `PUBLIC_*_DOMAINS` de `PUBLIC_*_URL`.
`@network:subnet:NOME` (v1.9.0) resolve-se no servidor, no deploy: `networkSubnetScript`
(`services/server/src/modules/stacks/network-subnet.ts`) substitui a diretiva, no ficheiro de ambiente
gravado, pelas sub-redes da rede `<projeto>_<NOME>`, criando-a com as etiquetas do Compose quando falta. No
formulário é só de leitura e a variável guarda a diretiva (`kind: 'network'` em `env-template.ts`; valor em
`resolve-basic.ts`). Usada por `AUTH_TRUSTED_PROXY_CIDRS` no FlowCore.
