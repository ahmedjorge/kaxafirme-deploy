# Metadados e regras de templates

## Plano e implementação

Implementar @describe, @optional, @validate, @reference, @when, @group e @keypair no engine
Kaxafirme e no formulário; adotar nos quatro inventários e sincronizar guias PT/EN e normas.
Validação focada antes de um único incremento minor por projeto para os pedidos relacionados.

Engine/formulário: @describe sem aliases, textos localizados e inertes, ajuda acessível,
grupos, opcionalidade, formatos e condições. Referências são só de leitura, atualizam com
a origem e herdam segredo. Geração RSA ocorre no browser em pares completos; campos gerados
são só de leitura e a metade privada é oculta. Uploads concorrentes descartam resultados
antigos; avanço/envio ficam bloqueados durante preparação. Resolver separado por responsabilidade.

Criado template próprio com 79 variáveis do exemplo/main (nomes apenas do ficheiro privado),
com grupos e descrições PT/EN. Email, monitorização e agente recebem condições; versão legada
referencia VERSION. ENCRYPTION_KEY hex64, identificador S3 hex20. Exemplo estático removido,
.gitignore e operação no README migrados. Guias públicos PT/EN e norma de manutenção completos.

Inventário: {"describe": 79, "group": 79, "optional": 7, "validate": 22, "when": 11, "reference": 1, "keypair": 0}.

## Contratos e segurança

Anotações são comentários por chave, não novas variáveis. Textos até 2000 caracteres,
campos desconhecidos/destinos inválidos/duplicados recusados. Referências e condições sem
ciclos, até 100 dependências. Formatos URL/email/domain/CIDR/port e comprimentos validados
sem rede, shell ou regex arbitrária. Até oito pares RSA completos de 2048/4096 bits, PEM
PKCS#8/SPKI, gerados em conjunto. Pares existentes preservados sem revalidar o formato ou
correspondência para compatibilidade PEM; o operador deve verificá-los no consumidor.

.env.main preservado nos quatro projetos e ausência dos seus segredos nos templates verificada.
Referências acompanham a origem explicitamente, sem regenerá-la; sem reutilização de segredos
entre finalidades independentes. Campos ocultos conservam valores incluídos no env: condições
são apresentação, não autorização/feature flag. Opcionalidade não remove exigências do consumidor.
Sem alteração de API, schema, tenant, permissões, volumes ou configuração ativa de serviço.

## Validações

- 116 testes focados frontend aprovados: parser/resolver, descrições, regras, ciclos/limites,
  referências, RSA correspondente/preservado/rotação conjunta, componentes e wizard completo,
  incluindo ficheiro antigo que termina depois do novo e máscara de segredo herdada.
- 4 contratos locais com engine real: 104/55/51/79 campos, inventários, descrições PT/EN e
  opções completas, grupos, restrições, preservação, par RSA e Compose config aprovados nos
  quatro projetos (incluindo deployment FlowCore). Um primeiro teste encontrou acesso S3
  vazio no template próprio; corrigido para hex20 e repetição aprovada. Apenas envs sintéticos
  em ficheiros privados temporários com limpeza; nenhum serviço iniciado.
- TypeScript, lint focado, make check-i18n e build aprovados. Markdown PT/EN no dist idênticos
  aos guias canónicos. Harness temporário não incluído no build.
- Chrome real, 390/1280 px: condições, opcionalidade, URL inválida, descrições/grupos/erros
  PT/EN, referência só de leitura/oculta, RSA correspondente, HTML inerte e download real do
  guia completo aprovados. Harness, perfis e servidor temporários limpos.
- FlowCore: 6 testes de fixture, 1 build-mode, 1 Mongo, 10 storage/Silo; gate secrets Compose
  e structure-check (31 regressões, estrutura e versão) aprovados.
- FlowDocs: structure-check (14 regressões estrutura, 6 versão, estrutura/versão) aprovado.
- FlowKey/Kaxafirme: formato/incremento verificados diretamente; sem esses gates Python.
- git diff --check e links normativos aprovados nas quatro raízes e submódulo frontend.

Avisos: currentId num useEffect preexistente de StackDialog; chunks Vite acima de 500 kB.
Sem erros bloqueantes. Não executadas suites completas dos backends, testes de credenciais
externas ou arranque de novas stacks. Alterações frontend no worktree do submódulo, sem commits.

## Versão e operação

v1.1.0 → v1.2.0, minor por novas funcionalidades compatíveis de provisionamento.
Sem publicação/redeploy: Kaxafirme validado em build/preview; consumidores não alteram
.env.main nem configuração efetiva. Atualizar a instância para Kaxafirme v1.2.0 antes de
usar todas as regras e importar @reference/@keypair. Exemplo estático removido também do
Kaxafirme; os três consumidores já o tinham removido. Históricos e artefactos desk preservados.
READMEs dos serviços sem mudança de runtime; operação documentada nos READMEs raiz.
Pendente operacional: publicar/redeploy do build se pretendido e validar valores externos
nas instalações reais. Não existe trabalho de código pendente neste escopo.
