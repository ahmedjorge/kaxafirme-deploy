# Instalação do MinIO

O projeto suporta três cenários. Em produção, mantenha os dados do MinIO fora
do disco temporário da aplicação e faça cópias de segurança noutro servidor ou
região. Um MinIO de nó e disco únicos reinicia automaticamente, mas continua a
ser um ponto único de falha.

## 1. Ubuntu com sudo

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

## 2. Servidor sem sudo, mas com Node/npm

Além de Node/npm, o alojamento precisa permitir binários Linux, portas TCP e
processos persistentes. npm sozinho não implementa um servidor MinIO: o script
descarrega o binário para o seu `HOME` e instala o PM2 localmente via npm.

Envie a pasta `bin/minio` ao servidor (por Git, SCP/SFTP ou File Manager do
cPanel), abra o terminal no diretório do projeto e execute:

```bash
bin/minio/install-user.sh --env-file .env.main
```

O PM2 recupera falhas do processo. Quando `crontab` está disponível, o script
também instala um watchdog de 5 minutos, útil quando o próprio PM2 ou o servidor
reinicia.

```bash
~/.local/bin/minio-userctl status
~/.local/bin/minio-userctl logs
~/.local/bin/minio-userctl restart
```

No alojamento compartilhado da A2 Hosting/hosting.com, confirme com o suporte:

- se processos binários persistentes são permitidos no plano;
- quais portas TCP podem ser publicadas;
- como mapear dois subdomínios HTTPS para as portas da API e do console;
- se o `crontab` do plano aceita o watchdog.

Se qualquer um destes recursos for bloqueado, não é possível tornar MinIO
confiável apenas com npm ou SSH. Nesse caso use o cenário externo.

## 3. MinIO/S3 externo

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
