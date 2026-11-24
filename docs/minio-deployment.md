# Armazenamento S3

## Migrar o armazenamento Docker para Silo

O Compose usa uma versão fixa da imagem pública do PGSTY Silo. `SILO_IMAGE`
permite selecionar outra tag ou digest. O serviço `minio` mantém o mesmo
endereço interno, as variáveis `MINIO_*` e o volume `miniodata_kaxafirme`.
Use o mesmo nome de projeto Compose, inclusive o mesmo `-p` se já o usava, para
montar o volume com os dados existentes.

1. Descarregue a imagem com `docker compose --env-file .env.main pull minio`.
2. Pare os clientes que escrevem no armazenamento e o serviço `minio`. Faça e
   valide uma cópia offline do volume inteiro, incluindo `.minio.sys`. Confira
   o campo `format` em `.minio.sys/format.json`. Os formatos `xl` e `xl-single`
   permitem a troca de imagem. Instalações antigas em modo `fs` ou gateway
   precisam exportar os objetos antes da migração.
3. Inicie o Silo com `docker compose --env-file .env.main up -d --no-deps --wait minio`.
   Confirme o volume montado, os buckets esperados e a leitura de objetos antes
   de voltar a iniciar os clientes. Para reverter, use o Compose anterior com
   o backup do volume tirado antes da migração.

[Guia de migração do PGSTY Silo](https://silo.pgsty.com/compatibility/migration/)

## Instalações externas de MinIO/S3

O projeto também suporta três cenários de instalação externa. Em produção,
mantenha os dados fora do disco temporário da aplicação e faça cópias de
segurança noutro servidor ou região. Um MinIO de nó e disco únicos reinicia
automaticamente, mas continua a ser um ponto único de falha.

### 1. Ubuntu com sudo

O instalador usa o binário oficial, valida SHA-256, cria o utilizador
`minio-user` e ativa um serviço systemd com `Restart=always`.

```bash
MINIO_BIND_ADDRESS=127.0.0.1 \
  bin/minio/install-sudo.sh --env-file .env.main
```

Por padrão, a API fica em `127.0.0.1:9000` e o console em
`127.0.0.1:9001`. Coloque Nginx/Caddy com HTTPS à frente do serviço. Para
permitir acesso direto pela rede, informe `MINIO_BIND_ADDRESS=0.0.0.0`, abra
somente as origens necessárias no firewall e configure TLS.

Comandos úteis:

```bash
sudo systemctl status minio
sudo journalctl -u minio -f
sudo systemctl restart minio
```

### 2. Servidor sem sudo

O modo leve não depende de Node/npm/PM2. Ele descarrega somente o binário MinIO
e usa um supervisor Bash no `HOME`. O alojamento ainda precisa permitir binários
Linux, portas TCP e processos persistentes.

Na página **Armazenamento**, abra **Instalar MinIO externo**, selecione
**Sem sudo (modo leve, apenas Bash)** e copie o comando apresentado. Ele baixa
o instalador diretamente do frontend publicado:

```bash
https://seu-kaxafirme/install-minio.sh
```

O comando gerado na interface inicia a instalação com `nohup` e grava o log em
`~/.local/state/kaxafirme-minio-installer/install.log`, por isso a sessão do
terminal pode ser fechada. Downloads parciais do MinIO ficam no cache do
utilizador e são retomados na execução seguinte. O supervisor Bash recupera
falhas do processo e, quando `crontab` está disponível, o script também instala
um watchdog de 5 minutos.

```bash
~/.local/bin/minio-userctl status
~/.local/bin/minio-userctl logs
~/.local/bin/minio-userctl restart
```

Para acompanhar a instalação iniciada pela interface:

```bash
tail -n 100 -f ~/.local/state/kaxafirme-minio-installer/install.log
```

No alojamento compartilhado da A2 Hosting/hosting.com, confirme com o suporte:

- se processos binários persistentes são permitidos no plano;
- quais portas TCP podem ser publicadas;
- como mapear dois subdomínios HTTPS para as portas da API e do console;
- se o `crontab` do plano aceita o watchdog.

Se qualquer um destes recursos for bloqueado, não é possível tornar MinIO
confiável apenas com npm ou SSH. Nesse caso use o cenário externo.

### 3. MinIO/S3 externo

Pode usar MinIO noutro VPS ou um fornecedor S3 compatível. O backend aceita URL
externa por `MINIO_ENDPOINT`. O configurador cria um backup e altera somente as
chaves MinIO do ficheiro indicado:

```bash
read -rsp 'Access key: ' MINIO_ACCESS_KEY; export MINIO_ACCESS_KEY; echo
read -rsp 'Secret key: ' MINIO_SECRET_KEY; export MINIO_SECRET_KEY; echo
bin/minio/configure-external.sh \
  --env-file .env.main \
  --endpoint https://s3.example.com \
  --bucket kaxafirme
unset MINIO_ACCESS_KEY MINIO_SECRET_KEY
```

Depois recrie o backend para carregar as variáveis. Para Docker Compose:

```bash
docker compose --env-file .env.main up -d --force-recreate backend
```

Não guarde os dados apenas no mesmo servidor instável da aplicação. Mantenha
backup externo e teste periodicamente a restauração.
