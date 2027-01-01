# Formato do inventário

Lista fiel do que o frontend (`services/app/src`) mostra e permite hoje. É o que nenhuma proposta pode perder.
Só leitura do código. Textos em pt-PT, com a grafia que o utilizador vê. Nunca copiar segredos, nomes, domínios ou IP
verdadeiros: usar `example.com` e `192.0.2.x`.

## 1. `inventario/<area>.md`

Por cada página (rota): uma linha com a pergunta a que responde; **Mostra** (colunas, cartões, separadores, estados);
**Permite** (todas as ações, de linha, em massa, menus, filtros, ordenação, atalhos, permissões pedidas);
**Formulários e janelas** que abre (id do ponto 2); **Custa hoje** (1 a 3 problemas concretos de uso, vistos no código).
Denso: listas curtas, sem prosa, sem repetir código. Até 250 linhas.

## 2. `forms/<area>.js`

Todos os formulários, diálogos, assistentes e confirmações com escrita da área, um por entrada:

```js
Object.assign(window.FORMS ||= {}, {
  'server-new': {
    title: 'Novo servidor', src: 'ServerDialog.tsx', page: 'servers', group: 'Servidores',
    layout: 'dialog',            // dialog: até ~7 campos · steps: assistente · page: longo · confirm: confirmação
    submit: 'Guardar servidor',  // verbo + objeto
    danger: false,               // true se destrói dados
    intro: 'uma linha, só se acrescentar',
    steps: [{ title: 'Ligação', fields: [
      { id: 'name', label: 'Nome', type: 'text', req: true, value: 'srv-exemplo', hint: '' },
      { id: 'auth', label: 'Autenticação', type: 'choice', options: ['Senha', 'Chave SSH'], value: 'Senha' },
      { id: 'key', label: 'Chave privada', type: 'code', when: ['auth', 'Chave SSH'] },
      { id: 'timeout', label: 'Tempo limite (s)', type: 'number', value: 30, adv: true },
    ] }],
  },
});
```

- `type`: text, password, email, url, number, date, time, select, multi (várias opções), choice (2 a 5 opções visíveis), switch, textarea, code, file,
  tags, env (tabela chave/valor), list (linhas repetíveis; `columns: [...]`), picker (escolher da lista de recursos; `options`),
  info (texto só de leitura em `value`), preview (resultado ou comando gerado em `value`).
- `adv: true`: raro, fica em «Mais opções». `when: [id, valor]` (ou `[id, [v1, v2]]`): só aparece nesse caso. `req: true`: obrigatório.
- Valores e opções inventados mas plausíveis; as opções fixas no código são as verdadeiras. Nenhum campo fica de fora.
- Formulários de criar e editar iguais: uma só entrada, com `edit: true`.
- No fim correr `node --check` no ficheiro e confirmar que carrega.
