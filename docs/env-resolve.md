# `kxf env resolve` — resolver o `.env.template` na pasta do projeto

```sh
cd ~/workspace/flowcore-deploy
kxf env resolve            # abre no current_stage do kaxf.yml
kxf env resolve prod       # abre em .env.prod
kxf env resolve --dir ../flowdocs-deploy
```

Abre uma janela com o formulário de variáveis do KaxaFirme (KXF) e grava `.env.<stage>` na pasta do projeto. Não usa o
servidor do KXF nem rede. Termina com 0 se gravou e com 1 se foi fechada sem gravar.

## Comportamento

- **Stages:** `stages` do `kaxf.yml` (ou `promote.yml`); sem manifesto, `main`, `dev`, `test` e `prod`. Um stage indicado
  no comando que não esteja na lista é acrescentado. `STAGE` fica sempre com o stage do ficheiro.
- **Ficheiro existente:** mantém valores, comentários, ordem e variáveis fora do template; só muda o que foi alterado e o
  que o template força com `!`. Um ficheiro novo segue o documento do template.
- **Gravação:** só depois da revisão das alterações. Se o ficheiro mudar entretanto no disco, não é substituído. Um
  ficheiro novo fica com permissões `0600`; se o Git não o ignorar, a revisão avisa.
- **Formato:** os valores são escritos de modo a serem lidos da mesma forma por `docker compose --env-file`, `source` e
  `kxf promote` (exceção: valores com várias linhas, que a shell lê com `\n` literal).
- **`@network:subnet:NOME`:** sub-rede de `<project>_<NOME>` no Docker local; se a rede não existir, é criada ao gravar com
  as etiquetas do Compose, como no deploy. Sem Docker, escrever a sub-rede no campo.
- **Gerar valor por comando:** corre com a shell e as permissões do utilizador, na pasta do projeto, só quando pedido (no
  servidor do KXF corre numa sandbox).

## Janela

| Sistema | Motor | Alternativa |
| --- | --- | --- |
| Linux | GTK 3 + WebKitGTK, por Python (`python3-gi`, `gir1.2-webkit2-4.1`) ou GJS | Chrome/Chromium/Edge/Brave em modo aplicação, depois o navegador |
| Windows | WebView2 | Edge/Chrome em modo aplicação, depois o navegador |
| macOS | WKWebView, por `osascript` | Chrome/Edge em modo aplicação, depois o navegador |

`--browser` abre logo no navegador; `--no-open` mostra só o endereço. A página é servida em `127.0.0.1`, numa porta
aleatória, com um endereço que funciona uma única vez e uma sessão própria.

## Código

- Interface: `services/app/src/env-resolver` (reutiliza o motor `lib/env-template` e os componentes `EnvTemplate*`);
  leitura e escrita do ficheiro em `services/app/src/lib/local-env.ts`.
- CLI: `cli/internal/envui`; a interface compilada fica em `cli/internal/envui/ui` e é incluída no Git, porque o `kxf`
  compila sem o frontend. Recompilar com `make env-resolver`.
