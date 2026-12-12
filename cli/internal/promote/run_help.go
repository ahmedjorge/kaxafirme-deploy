package promote

const (
	runHelp = `Usage: bin/promote run [deploy|infra|service|*] [+<extra-compose>] [options]

Run docker compose for local development with environment from .env.<current_stage>

Subcommands:
  (none)       Run the main docker-compose.yml
  deploy       Run docker-compose.deploy.yml (includes assets, services, and infra)
  infra        Run docker-compose.infra.yml (postgres, mongo, minio only)
  service      Run docker-compose.services.yml (services with infra dependencies)
  *            Run all compose files together

Extra Compose Files:
  +<name>      Add an extra compose file (e.g., +assets.port adds docker-compose.assets.port.yml)
  Can be used multiple times to add multiple files

Options:
  -d, --detach    Run in detached mode (background) [default: true]
  --no-logs       Don't follow logs after starting
  --build         Build images before starting
  --dev           Run the full stack in dev mode (no restart policy)
  --retry [count] Retry docker compose up on failure (default: 20)
  --force-recreate Force recreate containers
  --no-deps       Don't start linked services
  --rm            Remove containers when stopped
  -v, --volume    Remove named volumes when stopping
  Any other docker compose up options are passed through

Description:
  Starts docker compose using the .env.<current_stage> file defined in promote.yml.
  The current_stage is read from promote.yml (default: main).

  The command automatically detects and uses the correct .env file based on the
  current_stage configuration in promote.yml.

Examples:
  bin/promote run                         # Run main docker-compose.yml
  bin/promote run deploy                  # Run deploy configuration
  bin/promote run infra                   # Run infrastructure only (postgres, mongo, minio)
  bin/promote run service                 # Run application services with infra
  bin/promote run *                       # Run all compose files
  bin/promote run -d                      # Run detached
  bin/promote run infra -d                # Run infrastructure in background
  bin/promote run deploy --build          # Build before starting
  bin/promote run --dev                   # Run full stack in dev mode (no restart policy)
  bin/promote run service --dev --retry   # Run services in dev mode and retry on failure
  bin/promote run service --force-recreate # Force recreate containers
  bin/promote run +assets.port            # Run main + assets.port compose
  bin/promote run infra +assets.net       # Run infra + assets.net compose
  bin/promote run deploy +assets.port +assets.net -d  # Run deploy with extra files
`
	stopHelp = `Usage: bin/promote stop [deploy|infra|service|*] [options]

Stop docker compose services

Subcommands:
  (none)       Stop the main docker-compose.yml
  deploy       Stop docker-compose.deploy.yml
  infra        Stop docker-compose.infra.yml
  service      Stop docker-compose.services.yml
  *            Stop all compose files

Options:
  -v, --volumes   Remove named volumes
  -t, --timeout   Specify a shutdown timeout (default: 10s)
  Any other docker compose down options are passed through

Examples:
  bin/promote stop                        # Stop main compose
  bin/promote stop deploy                 # Stop deploy configuration
  bin/promote stop infra -v             # Stop infrastructure and remove volumes
`
	devHelp = `Usage: bin/promote dev [options]

Start the project in development mode.

Default behaviour (no flags):
  Starts all services detached with ` + "`" + `docker compose up -d --build` + "`" + `.
  The dev image is ultra-light (only Node + corepack + entrypoint).
  On first start the entrypoint runs ` + "`" + `pnpm install` + "`" + ` inside the container
  and stores a hash in the node_modules volume; subsequent starts skip
  the install and are near-instant.
  Source code is available immediately via bind mounts — NestJS and Vite
  pick up changes through inotify without any extra process.

  To react to lockfile changes without stopping containers use:
    bin/promote watch --service <svc> --path <lockfile>:-:exec \
        --exec "pnpm install --frozen-lockfile"

Configuration (promote.yml):
  dev.dockerfile      Dockerfile for dev builds (default: dev.dockerfile)
  dev.services        Service overrides (volumes, env, healthcheck) — generates
                      a temp overlay; replaces docker-compose.assets.dev.yml
  dev.volumes         Named volume declarations for dev
  dev.compose_files   Additional overlays appended after the generated dev overlay
                      (default: none)

Options:
  --watch       Enter Docker Compose Watch mode (monitors dev.dockerfile /
                dev-entrypoint.sh for rebuilds). Runs in the foreground.
  -h, --help    Show this help

Examples:
  bin/promote dev           # Start dev stack detached (fast, default)
  bin/promote dev --watch   # Start and enter watch mode (foreground)
`
)
