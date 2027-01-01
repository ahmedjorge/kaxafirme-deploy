# Regras do redesenho dos formulários

`hoje/<area>.js` é o inventário fiel e não se altera. `forms/<area>.js` é a proposta: os mesmos campos, mais simples.
É o que a pessoa vê e experimenta: **nenhuma nota sobre o código, nem «passo só quando…», nem «botão muda…»**. Só texto de produto.

## Forma

Igual ao FORMATO.md, mais: `was: ['id-de-hoje', …]` (formulários de hoje que este substitui), `from: ['campo-antigo', …]` num campo que
junta ou muda o nome de outros, e `gone: { 'id-antigo.campo': 'porquê' }` no formulário, para o que deixa de ser preciso mostrar.
`node verificar.mjs` confirma que tudo o que existe hoje tem sítio. `placeholder` para exemplos; `value` só para
valores por omissão sensatos. Campo para confirmar: `match: 'texto a escrever'` com `req: true`.

## Como simplificar

1. **Começar pelo essencial**: à vista só o que é preciso em 80 % dos casos (até 6 campos por secção). O resto `adv: true`, já com valor por omissão.
2. **Juntar duplicados**: criar e editar num só (`edit: true`); várias janelas seguidas numa só; variantes («esta instalação» e agente) num só formulário.
3. **Passos** (`steps`) só quando um depende do anterior; 2 a 4. Último passo «Rever» só quando a pessoa precisa de ver consequências (`preview`).
   Formulários longos mas independentes: `page`, em secções com nome. Até 7 campos: `dialog`.
4. **Confirmações** (`confirm`): `title` é a pergunta («Remover o volume?»), `intro` diz em 1 ou 2 frases o que acontece e a quem, com nomes de exemplo; `submit`
   é o verbo e o objeto («Remover volume»). `danger: true` só quando perde dados ou corta o serviço. Escrever o nome **só** quando há perda
   de dados irrecuperável, e uma só vez. Nunca duas janelas nem contagens. Sem campos «Consequência» e «Afetado»: isso é o `intro`.
   Sem `fields` quando basta o texto: `steps: [{ fields: [] }]`.
5. **`info`** só para algo que a pessoa precisa de ler para decidir; `preview` para o comando, o resumo ou o resultado, com conteúdo realista.
   Coisas que são botões ou estados, e não campos, vão para `gone` («passa a botão ao lado do campo»…).
6. **Condições**: usar `when` para só mostrar o que se aplica. Rótulos curtos; `hint` de uma frase só se evita um erro.

## Palavras (sempre estas)

Servidor · Stack · Container · Volume · Rede · Imagem · Domínio · Serviço partilhado · Ambiente · Stage · Snapshot da stack · Cofre.
Backup → **cópia**. Target, plano e regra de backup → **regra de cópia**. Storage/armazenamento → **destino**. Restore → **restaurar**.
Settings → definições. User/Group → utilizador/grupo. Down → **retirar do servidor**. Desvincular → **deixar de gerir**. Sync → sincronizar.
Start/Stop/Restart/Kill/Remove → iniciar/parar/reiniciar/forçar paragem/remover. Pull → descarregar imagem. Deploy/Redeploy → aplicar. Retenção → «guardar».
Port binding → porta publicada. Português europeu com todos os acentos, verbos nos botões, sem maiúsculas a meio das frases.

`group` (usar só estes): Servidores · Acesso ao servidor · Containers · Volumes e redes · Imagens · Limpeza · Stacks · Variáveis · Serviços partilhados ·
Domínios · Certificados · Zonas e firewall · nginx · Regras de cópia · Cópias · Destinos · Segurança · Integrações · Ambientes · Tokens e assinatura · Alertas e sistema.
