package promote

const watchHelp = `Usage: bin/promote watch [<name>] [options]

File watcher that reacts to local changes and drives running containers via
docker cp / docker exec / docker compose build — NO dependency on docker watch.
Uses inotifywait (inotify-tools) in persistent monitor mode; falls back to
md5sum polling.

NAMED WATCHER (configure in promote.yml)
  bin/promote watch              # run ALL watchers in parallel
  bin/promote watch <name>       # run a single named watcher

Schema (promote.yml):
  dev:
    watch:
      backend:             # watcher group / default service name
        actions:
          - path:   ./services/be/package.json
            action: exec+restart
            exec:
              - npm install
          - path:   ./services/be/dev.dockerfile
            action: rebuild

ACTIONS
  sync          docker cp host→container  (requires 'target')
  sync+restart  docker cp then restart
  sync+exec     docker cp then exec
  restart       restart service only
  exec          run commands inside container
  exec+restart  run commands then restart
  rebuild       docker compose build + up --no-deps
  recreate      up --force-recreate --no-deps (no rebuild)
  touch         docker exec touch <container-path> — notifies the service about
                the change without restarting. Requires 'target'. Maps the changed
                host path to the container path using path/target as root pair,
                so the service (Vite HMR, NestJS --watch) can do a partial reload.

FIELDS
  path     Host path (file or directory)
  action   See above
  target   Container path  (sync-type and touch)
  service  Compose service (optional; defaults to group name)
  exec     Shell commands to run inside the container

CLI OPTIONS  (ad-hoc mode)
  --service <name>           Target service
  --path <h>:<c>:<a>         Path spec (repeatable)
  --exec <cmd>               Shell command (repeatable)
  --interval <sec>           Polling interval (default: 2)
  --compose-files <f,f,...>  Override compose files
  -h, --help                 Show this help
`
