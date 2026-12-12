# Interpolação forçada editável

## Alteração

`!@interpolate` recalcula valores derivados sempre que o Kaxafirme resolve o template, incluindo
quando prepara uma atualização de stack. O campo deixa de ser só de leitura: pode ser editado, o
valor calculado pode ser reposto e, numa atualização, pode ser recuperado o valor anterior guardado
na stack. O valor escolhido é o que fica guardado depois de confirmar a atualização.

O comportamento aplica-se ao formulário e ao cálculo das dependências durante a edição. Valores
forçados atualizam-se quando as origens mudam, enquanto o operador ainda não os substituiu; uma
edição manual ou a escolha do valor anterior fica preservada até nova resolução do template.

## Superfície alterada

- Parser/resolver: valores forçados são calculados na resolução inicial e deixam de ser recalculados
  cegamente ao ler os campos do formulário.
- Formulário: interpolações forçadas editáveis, ação para restaurar o cálculo e ação para manter o
  valor existente da stack durante uma atualização.
- Guias PT/EN, i18n, README, changelog e versão atualizados para Kaxafirme `v1.5.0`.

## Evidência e limites

A revisão estática confirmou que os guias descrevem o mesmo comportamento do resolver e do
formulário. Os testes automatizados e o build não foram executados nesta alteração.
