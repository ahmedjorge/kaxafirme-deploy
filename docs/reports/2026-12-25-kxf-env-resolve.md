# `kxf env resolve`: evidências e limites (v1.15.0)

Guia: [env-resolve.md](../env-resolve.md).

## Verificado (Linux, Ubuntu)

- Janela GTK/WebKitGTK por Python e por GJS, e Chrome em modo aplicação, num ecrã virtual (Xvfb); fechar a janela termina o comando.
- Percurso completo em Chrome com o `.env.template` do FlowCore (108 variáveis): preencher, rever, gravar, fechar. As
  variáveis lidas por `docker compose --env-file` e por `source` são iguais, incluindo valores com `'`, `$` e espaços.
- `@network:subnet:domains` resolvida com a rede criada no Docker local. Voltar a gravar um stage resolvido não muda o ficheiro.
- `go vet` e `go test ./...` do `cli/`; `go vet` do pacote também para Windows e macOS; 364 testes do frontend (stacks,
  componentes de template, `lib`, documentação e janela), `make check-i18n`, typecheck e lint dos ficheiros alterados.

## Limites

- As janelas de Windows (WebView2) e de macOS (WKWebView por `osascript`) compilam ou estão escritas, mas não foram abertas nesses sistemas.
- Um ficheiro existente com linhas que não sejam `NOME=valor` é recusado, com o número da linha, em vez de ser reescrito.
