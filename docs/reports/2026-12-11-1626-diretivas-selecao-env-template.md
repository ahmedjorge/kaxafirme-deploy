# Diretivas de seleção de ambientes

## Plano e contrato

Implementar engine/formulário Kaxafirme e download das normas PT/EN; depois adotar os
seletores compatíveis nos três templates e atualizar as normas. Validar antes de incrementar.

Contrato: @choose:single/multiple e alias @opts, @yn, @boolean e @number com intervalo
incr/decr e passo positivo. Defaults opcionais via =valor; sem default, requer escolha.
CSV determinístico na ordem declarada para múltiplas; só aplicar a consumidores compatíveis.
Listas limitadas a 500 opções, até seis casas decimais e inteiros escalados seguros;
10000 opções somadas por template. Preservar valores existentes no resolver; valores fora
da lista ficam visíveis e requerem correção no formulário. Sem execução de shell.

## Alterações e validação local

Engine frontend em services/app: parser/resolver com metadados de seleção, expansão
numérica limitada e validação por chave. Select nativo simples/múltiplo no StackDialog,
validação antes de avançar e no envio final; remoção de entradas do template desativada.
Texto novo nos catálogos pt-PT e en-US, incluindo erros.

Adicionado link «Descarregar normas do .env.template» junto ao upload no passo de variáveis.
Ficheiros canónicos em services/app/public/docs/env-template.pt-PT.md e en-US.md; link segue
o idioma ativo e usa o base path do Vite. docs/env-templates.md, AGENTS e README sincronizados.
Não há rota autenticada nova nem acesso a ficheiros privados para o download.

Validação: 54 testes focados Vitest (parsing/resolução, limites, componentes, exemplos dos
dois guias, StackDialog e percurso completo do wizard), TypeScript, lint focado e build
aprovados. make check-i18n aprovado. Ambos os Markdown estão no dist byte a byte iguais
às fontes públicas. Chrome real em 390 e 1280 px confirmou layout dos componentes, escolha
por teclado, CSV múltiplo, rótulos acessíveis PT/EN e download real igual ao guia canónico EN.
Harness local de QA, perfis de browser e servidor temporário limpos; capturas em /tmp.

Lint: um aviso preexistente de react-hooks/exhaustive-deps em StackDialog (currentId);
o mesmo efeito/dependências existe em HEAD. Build: aviso de chunks acima de 500 kB.
Sem falhas bloqueantes. Suite completa da app e backend não executadas; backend inalterado.
Alterações do frontend permanecem no worktree do submódulo services/app, sem commits.

## Integração e segurança

Teste de contrato local usando o parser/resolver real verificou os três inventários
(104/55/51 variáveis), preservação de todos os defaults convertidos e dos valores existentes,
e configuração Compose com valores sintéticos, sem ler passwords de .env.main.
Os exemplos de raiz removidos continuam ausentes nos três projetos consumidores.
@yn e seleção múltipla estão implementados/documentados/testados, mas não foram aplicados
artificialmente a variáveis sem contrato yes/no ou lista finita CSV. Intervalos locais são
escolhas de provisionamento, não redefinem os limites de runtime dos consumidores.

Sem alteração de tenant, autorização, schema, volumes ou credenciais ativas. Templates e
guias públicos não contêm segredos reais. git diff --check e links normativos aprovados.

## Versão e operação

v1.0.16 → v1.1.0, incremento minor por nova funcionalidade compatível de provisionamento.
Formato existente preservado (três componentes no Kaxafirme, quatro nos consumidores).
Sem publicação ou redeploy da instância Kaxafirme; frontend validado em build/preview local.
Templates consumidores só devem ser importados após atualizar o Kaxafirme para v1.1.0.
Nenhuma configuração efetiva dos serviços consumidores foi alterada, pelo que não houve
redeploy desses serviços. README dos serviços sem alteração operacional além do formulário
no frontend Kaxafirme, documentado no README raiz.

Pendente operacional: disponibilizar o build atualizado na instância utilizada e preencher
os campos específicos ao provisionar instalações reais. Não houve teste de credenciais
externas nem arranque completo de novas stacks.
