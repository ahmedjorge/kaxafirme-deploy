# Remoção de imagens e volumes

A interface envia `DELETE /servers/:id/docker/images/:ref?async=true` ou
`DELETE /servers/:id/docker/volumes/:name?async=true`. O backend responde com
`accepted` e `taskId` depois de guardar o pedido na fila BullMQ `docker-removals`.
O Redis é o mesmo usado pelos backups; não são necessárias migrações de base de dados.

A interface consulta `GET /servers/:id/docker/removals/:taskId` até obter um
resultado. Apenas o utilizador que iniciou a operação pode consultar esse resultado.
Falhas temporárias dessas consultas repetem apenas GET, nunca DELETE. Uma perda de
resposta continua a ser um resultado incerto: atualizar a lista antes de repetir.

O consumidor executa duas operações simultâneas por instância de backend.
Não há tentativas automáticas de repetir uma remoção falhada ou interrompida.
Pedidos que aguardaram mais de dez minutos expiram, para não executar intenções
antigas depois de uma indisponibilidade. Resultados concluídos ficam até uma hora
e falhas até um dia, com limite de mil registos para cada estado.

As verificações Docker são dirigidas ao recurso pedido. Containers parados também
contam como referências em uso. Volumes não são removidos com `--force`, e volumes
identificados como pertencentes ao KaxaFirme são protegidos. O Docker faz a última
verificação de referências durante a remoção. Um recurso que já desapareceu é
considerado concluído. Tags de imagens são removidas pela referência específica;
imagens sem tag usam o ID completo. O inventário deduplica entradas de digests.

A remoção invalida o cache sem iniciar imediatamente uma inspeção completa de
disco para cada item. As notificações do inventário são agrupadas com atraso de
dois segundos; a interface atualiza a lista no fim do lote.

Os endpoints sem `async=true` continuam síncronos para compatibilidade. Publicar
backend e frontend para usar o novo fluxo. Não se garante ausência de conflitos
Docker ou falhas de rede: são apresentados como falhas reais, sem esconder o resultado.
