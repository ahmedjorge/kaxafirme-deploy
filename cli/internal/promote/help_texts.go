// Code generated from bin/src/promote-help.sh; the texts are the public contract of each command.
package promote

// helpTexts holds `promote <command> --help` and the main usage text, keyed by command.
var helpTexts = map[string]string{
	"usage": `Usage: bin/promote <command> [options]

Build policy: promote only builds images; all builds export BUILD_WITH_TEST=false, overriding caller/env values.
Build concurrency: services build in parallel (PROMOTE_BUILD_JOBS, default 3; 1 = serial).
Registry concurrency: an authenticated publish pushes and promotes services in parallel
(PROMOTE_PUSH_JOBS, default 3; 1 = serial). PROMOTE_API_THROTTLE=1 restores the paced, serial calls.
Publish pipeline: 'publish next' pushes each image as soon as its build ends, while the others still build
(PROMOTE_PUBLISH_PIPELINE=0 = build everything first, then push). A build is retried only after a network or
registry failure; PROMOTE_BUILD_RETRY_ALL=1 retries every failure.

Commands:
  init [--force]
    Initialize promote project structure with auto-discovery

  plan [--from <stage>] [--to <stage>] [--from-version <ver>] [--to-version <ver>] [--version <ver>] [--dockerhub <account>] [--service <name>]
    Generate promotion plan

  stage|promote [--from <stage>] [--to <stage>] [--from-version <ver>] [--to-version <ver>] [--version <ver>] [--force] [--dockerhub <account>] [--service <name>]
    Execute promotion (remote alias)

  publish|main [--build] [--dockerhub <account>] [--service <name>]
    Publish local main images to remote (skips if already exists)

  republish [stage] [--build] [--dockerhub <account>] [--service <name>] [--version <ver>]
    Republish local main images to remote (overwrites if exists)
    If stage is specified, also promotes from main to that stage

  publish next <stage> [--major] [--minor] [--patch] [--bump] [--full] [--dockerhub <account>] [--service <name>] [--with-git]
    Increment version, build, publish and promote to target stage

  build [--next] [--major] [--minor] [--patch] [--bump] [--full] [--dockerhub <account>] [service...]
    Build Docker images for services

  pull [service...]
    Pull Docker images from remote

  downgrade [--from <stage>] [--to <stage>] [--from-version <ver>] [--to-version <ver>] [--version <ver>] [--dockerhub <account>]
    Downgrade promotion

  status [--stage <stage>]
    List Docker image tags status

  check [docker|env|all]
    Validate Docker installation, environment setup, and prerequisites

  context export [--bin] [--include-sensitive] [--online]
    Export configured implementation context or deploy the dynamic Cloudflare proxy

  context serve [--host <host>] [--port <port>]
    Serve a fresh, authenticated context package on every GET

  stages create|add <name> [--before <stage>] [--after <stage>]
    Create new stage

  stages list|ls
    List all stages

  stages remove|delete|rm <name>
    Remove a stage

  normalize image <project-name> [--stage <stage>] [--all-stages] [--check] [--dry-run]
    Normalize image names to standard naming convention

  run [deploy|infra|service|*] [-d] [--build] [--force-recreate]
    Run docker compose with .env.<current_stage> configuration

  stop [deploy|infra|service|*] [-v] [-t <timeout>]
    Stop docker compose services

  dev [--no-watch]
    Start project in development mode (bind-mount source, docker compose watch)

  watch --service <name> --path <host>:<container>:<action> [--exec <cmd>]
    Generic file watcher that syncs changes into running containers

  auth create <username>
    Create Docker authentication for a user

  auth copy <username> [username...]
    Merge authentication from users into the local project config

  auth setup [--force]
    Auto-setup auth for all Docker users in images

  auth list|ls
    List available Docker authentications

Options:
  --from <stage>       Source stage (auto-detected if not specified)
  --to <stage>         Target stage (auto-detected if not specified)
  --from-version <ver> Source version (must be used with --to-version, or use --version for both)
  --to-version <ver>   Target version (must be used with --from-version, or use --version for both)
  --version <ver>      Set both from-version and to-version to this value
  --dockerhub <account> Target an account/namespace; repeat it for multiple accounts
  --dockerhub '*'       Target every account profile copied to .promote/ (quote or escape *)
  --service <name>     Specific service to promote (can be used multiple times)
  --before <stage>     Insert new stage before this stage
  --after <stage>     Insert new stage after this stage
  --stage <stage>      Stage to check status for (default: all stages)
  --build              Build images before publishing

Examples:
  bin/promote init                     # Initialize project structure
  bin/promote init --force             # Overwrite existing files
  bin/promote auth setup               # Auto-setup Docker auth for all users
  bin/promote auth create brainsoftstp # Create Docker auth for user
  bin/promote auth copy brainsoftstp   # Copy auth to local project
  bin/promote auth list                # List available authentications
  bin/promote plan --from main --to prod
  bin/promote plan --to prod              # Auto-detects from (previous stage)
  bin/promote stage --from dev --to test
  bin/promote stage --from main --to prod --from-version v1.0.5 --to-version v1.0.5
  bin/promote stage --to prod --service myapp    # Promote only specific service
  bin/promote publish next prod                  # Increment the last segment, build, publish and promote to prod
  bin/promote publish next prod --major          # Increment major version
  bin/promote publish next prod --minor          # Increment minor version
  bin/promote publish next prod --patch          # Increment patch version
  bin/promote publish next prod --bump           # Increment major and minor
  bin/promote publish next prod --full           # Increment all version parts
  bin/promote build                     # Build all services
  bin/promote build --service backend   # Build only backend
  bin/promote build --service backend --service web-demo  # Build multiple services
  bin/promote build --next              # Increment the last segment and build
  bin/promote pull                      # Pull all images
  bin/promote publish                    # Publish local main to remote (skips if exists)
  bin/promote publish --service backend  # Publish only backend
  bin/promote republish                  # Republish local main to remote (overwrites if exists)
  bin/promote republish --service backend  # Republish only backend
  bin/promote republish prod              # Republish and promote to prod
  bin/promote republish prod --service backend  # Republish and promote only backend to prod
  bin/promote status                     # Show all stages image status
  bin/promote stages create staging --after dev
  bin/promote stages list
  bin/promote normalize image flowcore-be --check    # Check naming compliance
  bin/promote normalize image flowcore-be --all-stages  # Normalize all stages
  bin/promote run                      # Run main docker-compose.yml
  bin/promote run deploy               # Run deploy configuration
  bin/promote run infra -d             # Run infrastructure in background
  bin/promote run --dev                # Run full dev stack with restart disabled
  bin/promote run service --build      # Build and run services
  bin/promote run *                    # Run all compose files
  bin/promote stop                     # Stop main compose
  bin/promote stop deploy -v           # Stop deploy and remove volumes
  bin/promote stop infra               # Stop infrastructure only
  bin/promote dev                      # Start dev stack (hot-reload via bind mounts + watch)
  bin/promote dev --no-watch           # Start dev stack detached without watch loop
  bin/promote watch --service backend \
      --path ./src:/app/src:sync+restart      # Sync and restart on change
  bin/promote watch --service backend \
      --path ./prisma:/app/prisma:sync+exec \
      --exec "pnpm exec prisma generate"      # Sync then exec command
  bin/promote watch --service backend \
      --path ./pnpm-lock.yaml:-:rebuild       # Rebuild image when lockfile changes
  bin/promote context export --bin            # Export AI context including bin/
  bin/promote context export --online         # Publish safe context via Cloudflare

Note: 'main' is the default entry stage and always exists.
`,
	"build": `Build Docker images for services

Usage: bin/promote build [--next] [--major] [--minor] [--patch] [--bump] [--full] [--dockerhub <account>] [--service <name>] [--retry <count>] [service...]

Options:
  --next                 Increment version before building (default: the last version segment)
  --major                Increment major version (e.g., v1.0.1 -> v2.0.0)
  --minor                Increment minor version (e.g., v1.0.1 -> v1.1.0)
  --patch                Increment patch version (e.g., v1.0.1 -> v1.0.2)
  --bump                 Increment major and minor (e.g., v1.0.1 -> v2.1.0)
  --full                 Increment major, minor and patch (e.g., v1.0.1 -> v2.1.1)
  --dockerhub <account>  Target an account; repeat it for multiple accounts, or use '*' for copied local profiles
  --service <name>       Specific service to build (can be used multiple times)
  --retry <count>        Number of retry attempts (default: 20)

Arguments:
  service...             Specific services to build (alternative to --service)

Description:
  Build Docker images for the specified services. If no services are specified,
  all services with build configuration will be built.

  Services can be specified either as positional arguments or using --service
  flag (can be used multiple times).

  When --next is specified with version flags, the VERSION file is incremented
  before building.

  The command:
  - Detects build contexts from docker-compose configuration
  - Prepares images natively (no Node.js/tsc required)
  - Builds images with retry mechanism (up to 20 attempts)

Examples:
  bin/promote build                    # Build all services
  bin/promote build backend web-demo   # Build specific services
  bin/promote build --service backend  # Build backend only
  bin/promote build --service backend --service web-demo  # Build multiple
  bin/promote build --next             # Increment the last segment and build
  bin/promote build --next --major     # Increment major version and build
`,
	"pull": `Pull Docker images from remote

Usage: bin/promote pull [service...]

Arguments:
  service...             Specific services to pull (pulls all if not specified)

Description:
  Pull Docker images from the remote registry for the specified services.
  If no services are specified, all service images will be pulled.

Examples:
  bin/promote pull                    # Pull all images
  bin/promote pull backend            # Pull specific service image
`,
	"next": `Increment version, build, publish and promote to target stage

Usage: bin/promote publish next <stage> [--major] [--minor] [--patch] [--bump] [--full] [--dockerhub <account>] [--service <name>] [--with-git]

Arguments:
  stage                  Target stage to promote to

Options:
  --major                Increment major version (e.g., v1.0.1 -> v2.0.0)
  --minor                Increment minor version (e.g., v1.0.1 -> v1.1.0)
  --patch                Increment patch version (e.g., v1.0.1 -> v1.0.2)
  --bump                 Increment major and minor (e.g., v1.0.1 -> v2.1.0)
  --full                 Increment major, minor and patch (e.g., v1.0.1 -> v2.1.1)
  --dockerhub <account>  Target an account; repeat it for multiple accounts, or use '*' for copied local profiles
  --service <name>       Specific service to promote (can be used multiple times)
  --with-git             Also publish the release in Git: the version and latest tags of every service

Description:
  Complete promotion cycle with version increment:
  1. Checks that the Git branch is not behind its upstream
  2. Increments version according to specified flags (default: the last version segment)
  3. Builds images with new version
  4. Publishes main images to remote
  5. Commits the VERSION file alone and pushes it to the branch upstream
  6. Promotes from main through chain to target stage

  The number of version segments is kept (v1.2.3 -> v1.2.4, v1.2.3.4 -> v1.2.3.5).
  --major, --minor and --patch bump the 1st, 2nd and 3rd segment and zero the ones after it
  (v8.38.13.1 --patch -> v8.38.14.0); without a flag the last segment is bumped.

  If any step up to the push fails, the version is automatically reverted.
  A Git conflict aborts the command: a branch behind its upstream stops it
  before VERSION changes; a rejected push undoes the commit and restores VERSION.

Examples:
  bin/promote publish next prod                  # Increment the last segment, build, publish, promote to prod
  bin/promote publish next prod --major          # Increment major version
  bin/promote publish next prod --minor          # Increment minor version
  bin/promote publish next prod --bump           # Increment major and minor
  bin/promote publish next prod --full           # Increment all version parts
  bin/promote publish next test --service backend # Promote only backend to test
`,
	"plan": `Generate promotion plan

Usage: bin/promote plan [--from <stage>] [--to <stage>] [--from-version <ver>] [--to-version <ver>] [--version <ver>] [--dockerhub <account>] [--service <name>]

Options:
  --from <stage>         Source stage (auto-detected if not specified)
  --to <stage>           Target stage (auto-detected if not specified)
  --from-version <ver>   Source version (must be used with --to-version, or use --version for both)
  --to-version <ver>     Target version (must be used with --from-version, or use --version for both)
  --version <ver>        Set both from-version and to-version to this value
  --dockerhub <account>  Target an account; repeat it for multiple accounts, or use '*' for copied local profiles
  --service <name>       Specific service to promote (can be used multiple times)

Description:
  Generate a promotion plan showing which services will be promoted from
  source stage to target stage. The plan is saved to /tmp/docker_promote_plan.txt.

  Version flag behavior:
  - If neither --from-version nor --to-version is specified, uses project VERSION
  - If --version is specified, sets both from-version and to-version to this value
  - If only one of --from-version or --to-version is specified, both must be provided
  - When both are specified, they must have different values
  - The from-version must have been published to the source stage

Examples:
  bin/promote plan --from main --to prod
  bin/promote plan --to prod              # Auto-detects from (previous stage)
  bin/promote plan --to prod --service backend
  bin/promote plan --from main --to prod --from-version v1.0.0 --to-version v1.1.0
  bin/promote plan --from main --to prod --version v1.0.0
`,
	"stage": `Execute promotion (remote alias)

Usage: bin/promote stage|promote [--from <stage>] [--to <stage>] [--from-version <ver>] [--to-version <ver>] [--version <ver>] [--force] [--dockerhub <account>] [--service <name>]

Options:
  --from <stage>         Source stage (auto-detected if not specified)
  --to <stage>           Target stage (auto-detected if not specified)
  --from-version <ver>   Source version (must be used with --to-version, or use --version for both)
  --to-version <ver>     Target version (must be used with --from-version, or use --version for both)
  --version <ver>        Set both from-version and to-version to this value
  --force                Force promotion even if already at target
  --dockerhub <account>  Target an account; repeat it for multiple accounts, or use '*' for copied local profiles
  --service <name>       Specific service to promote (can be used multiple times)

Description:
  Execute promotion by creating remote aliases for images. The command
  automatically detects the promotion chain and promotes through all
  intermediate stages from source to target.

  Version flag behavior:
  - If neither --from-version nor --to-version is specified, uses project VERSION
  - If --version is specified, sets both from-version and to-version to this value
  - If only one of --from-version or --to-version is specified, both must be provided
  - When both are specified, they must have different values
  - The from-version must have been published to the source stage

Examples:
  bin/promote stage --from dev --to test
  bin/promote stage --from main --to prod --from-version v1.0.5 --to-version v1.1.0
  bin/promote stage --to prod --service myapp
  bin/promote stage --from main --to prod --version v1.0.0
`,
	"publish": `Publish local main images to remote

Usage: bin/promote publish|main [--build] [--dockerhub <account>] [--service <name>]
       bin/promote publish next [stage] [--major] [--minor] [--patch] [--bump] [--full] [--dockerhub <account>] [--service <name>] [--with-git]

Options:
  --build                Build images before publishing
  --dockerhub <account>  Target an account; repeat it for multiple accounts, or use '*' for copied local profiles
  --service <name>       Specific service to publish (can be used multiple times)

Subcommands:
  next                   Increment version, build, publish and promote to target stage

Description:
  Build and push local main images to the remote registry.
  This command will skip publishing if the image already exists remotely.
  Use 'republish' command to overwrite existing images.

  Services can be specified using --service flag (can be used multiple times).
  If no services are specified, all services with build configuration will be published.

  When using 'publish next' with a stage, the command performs a complete promotion cycle:
  1. Increments version according to specified flags (default: the last version segment)
  2. Builds images with new version
  3. Republishes main images to remote (overwrites if exists)
  4. Promotes from main through chain to target stage

  When using 'publish next' without a stage, the command only:
  1. Increments version according to specified flags (default: the last version segment)
  2. Builds images with new version
  3. Republishes main images to remote (overwrites if exists)

  'publish next' always publishes the images to Docker Hub and then commits the VERSION
  file alone and pushes it to the upstream of the current branch. If the branch is behind
  its upstream the command aborts before changing VERSION; if the push is rejected the
  commit is undone and VERSION is restored. --with-git only adds the Git release: the
  version and latest tags of every service, created and pushed (off by default).

  When using --build flag with 'publish' (without 'next'), the command will:
  1. Build specified images (or all if none specified)
  2. Publish main images to remote (skips if exists)

Examples:
  bin/promote publish
  bin/promote main
  bin/promote publish --build                   # Build and publish
  bin/promote publish --service backend         # Publish only backend
  bin/promote publish --service backend --service web-real  # Publish specific services
  bin/promote publish next                      # Increment the last segment, build, publish to main only
  bin/promote publish next --minor              # Increment minor, build, publish to main only
  bin/promote publish next prod                 # Increment the last segment, build, publish, promote to prod
  bin/promote publish next prod --major         # Increment major version
  bin/promote publish next prod --bump          # Increment major and minor
`,
	"republish": `Republish local main images to remote (overwrites if exists)

Usage: bin/promote republish [stage] [--no-build] [--dockerhub <account>] [--service <name>] [--version <ver>]

Arguments:
  stage                  Target stage to promote to after republishing (optional)

Options:
  --no-build             Skip building images (build is performed by default)
  --dockerhub <account>  Target an account; repeat it for multiple accounts, or use '*' for copied local profiles
  --service <name>       Specific service to republish (can be used multiple times)
  --version <ver>        Version to republish (uses project VERSION if not specified)

Description:
  Build and push local main images to the remote registry, overwriting
  existing images if they already exist remotely. This is the command to use
  when you need to force a re-push of images.

  By default, images are built before republishing. Use --no-build to skip
  the build step and republish existing local images.

  If a stage is specified, the command will:
  1. Build images (unless --no-build is used)
  2. Republish main images to remote (overwrites if exists)
  3. Promote from main through the chain to the specified stage

  Services can be specified using --service flag (can be used multiple times).
  If no services are specified, all services with build configuration will be republished.

  The --version flag allows you to republish a specific version instead of the current VERSION.

Examples:
  bin/promote republish                           # Build and republish (default)
  bin/promote republish --no-build                # Republish without building
  bin/promote republish --service backend         # Build and republish only backend
  bin/promote republish --service backend --service web-real  # Build and republish specific services
  bin/promote republish --version v1.0.0          # Build and republish version v1.0.0
  bin/promote republish prod                      # Build, republish and promote to prod
  bin/promote republish prod --service backend    # Build, republish and promote only backend to prod
`,
	"status": `List Docker image tags status

Usage: bin/promote status [--stage <stage>]

Options:
  --stage <stage>        Stage to check status for (default: all stages)

Description:
  Show the status of Docker images for the specified stage(s).
  For each service, checks both local and remote registry status:

  Status indicators:
    ✅ SYNCED       - Image exists locally and remotely with same digest
    ⚠️  DIFFERENT   - Image exists in both but digests don't match
    📍 LOCAL ONLY    - Image exists only locally (not published)
    ☁️  REMOTE ONLY   - Image exists only in remote (needs pull)
    ❌ NOT FOUND      - Image doesn't exist in either location

  Shows creation date, size (for local images), and truncated digests.

Examples:
  bin/promote status                     # Show all stages image status
  bin/promote status --stage prod        # Show specific stage image status
`,
	"downgrade": `Downgrade promotion

Usage: bin/promote downgrade [--from <stage>] [--to <stage>] [--from-version <ver>] [--to-version <ver>] [--version <ver>] [--dockerhub <account>]

Options:
  --from <stage>         Source stage (defaults to current stage)
  --to <stage>           Target stage (defaults to previous stage)
  --from-version <ver>   Source version (must be used with --to-version, or use --version for both)
  --to-version <ver>     Target version (must be used with --from-version, or use --version for both)
  --version <ver>        Set both from-version and to-version to this value
  --dockerhub <account>  Target an account; repeat it for multiple accounts, or use '*' for copied local profiles

Description:
  Downgrade images from a higher stage to a lower stage.
  This creates remote aliases pointing the target stage tags
  to the source stage images.

  Version flag behavior:
  - If neither --from-version nor --to-version is specified, uses project VERSION
  - If --version is specified, sets both from-version and to-version to this value
  - If only one of --from-version or --to-version is specified, both must be provided
  - When both are specified, they must have different values
  - The from-version must have been published to the source stage

Examples:
  bin/promote downgrade                  # Downgrade from current to previous
  bin/promote downgrade --from prod --to dev
  bin/promote downgrade --from prod --to dev --from-version v1.1.0 --to-version v1.0.0
  bin/promote downgrade --from prod --to dev --version v1.0.0
`,
	"stages": `Stage management commands

Usage: bin/promote stages <subcommand> [options]

Subcommands:
  create|add <name> [--before <stage>] [--after <stage>]
    Create a new stage

  list|ls
    List all stages in hierarchy

  remove|delete|rm <name>
    Remove a stage

Options:
  --before <stage>       Insert new stage before this stage
  --after <stage>       Insert new stage after this stage

Examples:
  bin/promote stages create staging --after dev
  bin/promote stages list
  bin/promote stages remove staging
`,
	"normalize": `Normalize image names to standard naming convention

Usage: bin/promote normalize image <project-name> [options]

Arguments:
  project-name           Project name for the image prefix (e.g., flowcore-be)

Options:
  --stage <stage>        Target specific stage (default: current stage)
  --all-stages           Check/normalize all stages
  --check                Only check compliance, don't make changes
  --dry-run              Show what would be changed without making changes
  --help, -h             Show this help message

Naming Standard:
  Pattern: $DOCKERHUB/private:$projectName-${ServiceName}-${STAGE}-${VERSION}
  Example: brainsoftstp/private:flowcore-be-backend-main-v1.0.6

Description:
  Analyzes and normalizes Docker image names to follow the standard convention.
  The command can either check compliance (--check) or apply normalization.

  When normalizing:
  - Creates new tags following the standard pattern
  - Pushes normalized images to the registry
  - Preserves original images

  Docker Hub namespace resolution:
  - DOCKERHUB environment variable
  - DOCKERHUB file
  - brainsoftstp default

Examples:
  bin/promote normalize image flowcore-be
                         # Normalize images for flowcore-be project

  bin/promote normalize image flowcore-be --check
                         # Check if all images follow the standard

  bin/promote normalize image flowcore-be --check --all-stages
                         # Check all stages (main, dev, test, prod)

  bin/promote normalize image flowcore-be --stage prod --dry-run
                         # Show what would change for prod stage

  bin/promote normalize image flowcore-be --all-stages
                         # Normalize images across all stages
`,
	"auth": `Docker authentication management commands

Usage: bin/promote auth <subcommand> [options]

Subcommands:
  create <username>    Create Docker authentication for a user
  copy <username>...   Copy isolated authentication profiles to the project
  setup [--force]      Auto-setup auth for all Docker users in images
  list|ls              List available Docker authentications

Description:
  Manage Docker Hub authentications for multiple accounts.
  Authentications are stored in ~/.promote/<username> and can be
  copied to project directories for use with docker --config.

  This allows managing multiple Docker Hub accounts (e.g., personal,
  company, client) and easily switching between them.

Subcommand Details:

  auth create <username>
    Creates a new Docker authentication for the specified username.
    Prompts for password/access token and stores credentials in
    ~/.promote/<username>/config.json

    Example:
      bin/promote auth create brainsoftstp

  auth copy <username> [username...]
    Copies authentication from one or more users to the current project.
    Each authentication is copied to ./.promote/<username>/config.json.
    This keeps Docker Hub accounts separate; use --dockerhub <username> to
    select the profile when building, publishing, or promoting.

    Example:
      bin/promote auth copy brainsoftstp
      bin/promote auth copy user1 user2

  auth setup [--force]
    Automatically analyzes all Docker images with build configuration,
    extracts Docker Hub usernames from image names, and ensures each
    user has authentication configured locally.

    Steps:
      1. Checks if an authentication profile exists locally
      2. If not, tries to copy from ~/.promote/<username>
      3. If not in ~/.promote, prompts to create authentication
      4. Copies it to ./.promote/<username>/config.json

    Example:
      bin/promote auth setup
      bin/promote auth setup --force

  auth list
    Lists all available authentications stored in ~/.promote/

    Example:
      bin/promote auth list

Examples:
  bin/promote auth create brainsoftstp    # Create auth for brainsoftstp
  bin/promote auth copy brainsoftstp      # Copy to current project
  bin/promote auth list                   # List all stored auths
`,
	"run": `Run docker compose for local development with environment from .env.<current_stage>

Usage: bin/promote run [deploy|infra|service|*] [options]

Subcommands:
  (none)       Run the main docker-compose.yml
  deploy       Run docker-compose.deploy.yml (includes assets, services, and infra)
  infra        Run docker-compose.infra.yml (postgres, mongo, minio only)
  service      Run docker-compose.services.yml (services with infra dependencies)
  *            Run all compose files together

Options:
  -d, --detach      Run in detached mode (background)
  --build           Build images before starting
  --dev             Run full stack with dev.dockerfile and dev compose overlay
  --retry [count]   Retry docker compose up on failure (default: 20)
  --force-recreate  Force recreate containers
  --no-deps         Don't start linked services
  --rm              Remove containers when stopped
  -v, --volume      Remove named volumes when stopping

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
  bin/promote run --dev                   # Run full stack in dev mode (restart: no)
  bin/promote run service --force-recreate # Force recreate containers
`,
	"stop": `Stop docker compose services

Usage: bin/promote stop [deploy|infra|service|*] [options]

Subcommands:
  (none)       Stop the main docker-compose.yml
  deploy       Stop docker-compose.deploy.yml
  infra        Stop docker-compose.infra.yml
  service      Stop docker-compose.services.yml
  *            Stop all compose files

Options:
  -v, --volumes   Remove named volumes
  -t, --timeout   Specify a shutdown timeout (default: 10s)

Description:
  Stops docker compose services using the .env.<current_stage> file.
  The current_stage is read from promote.yml (default: main).

Examples:
  bin/promote stop                        # Stop main compose
  bin/promote stop deploy                 # Stop deploy configuration
  bin/promote stop infra -v               # Stop infrastructure and remove volumes
  bin/promote stop * -t 30                # Stop all with 30s timeout
`,
	"dev": `Start the project in development mode using Docker Compose Watch.

Usage: bin/promote dev [options]

Description:
  Starts all services using dev.dockerfile (or the dockerfile configured
  under "dev.dockerfile" in promote.yml). Source code is mounted directly
  from the host via bind mounts defined in docker-compose.assets.dev.yml,
  enabling instant hot-reload via inotify without any file-copy step.

  Images are only rebuilt when lockfiles or dev.dockerfile itself change —
  a rebuild trigger configured in the "develop.watch" section of the dev
  compose overlay. Regular code edits are reflected immediately through the
  bind mounts without any rebuild.

Configuration in promote.yml:
  dev:
    dockerfile: dev.dockerfile          # which Dockerfile to use (default: dev.dockerfile)
    compose_files:                      # extra overlay files to apply
      - docker-compose.assets.dev.yml

Options:
  --no-watch    Start containers in detached mode and exit (no watch loop)
  -h, --help    Show this help

Examples:
  bin/promote dev              # Start and enter watch mode (recommended for daily dev)
  bin/promote dev --no-watch   # Start detached (useful from CI or one-off scripts)
`,
	"watch": `Generic file watcher that syncs local changes into running containers.

Usage: bin/promote watch --service <name> --path <spec> [options]

Description:
  Monitors host paths and reacts to changes by copying files into the
  running container and/or running commands inside it. Complements
  Docker Compose Watch for scenarios that need finer control over what
  happens on each change (e.g., regenerating a schema, linting, selective
  restart).

  Uses inotifywait (inotify-tools) when available for zero-latency
  notification; falls back to md5sum polling otherwise.

PATH SPEC FORMAT
  --path <host-path>:<container-path>:<action>

  action values:
    sync              Copy <host-path> into container at <container-path> (default)
    sync+restart      Copy then restart the service
    sync+exec         Copy then run each --exec command inside the container
    rebuild           Rebuild the image and recreate the container
                      (container-path is ignored; use "-" as placeholder)
    exec              Run each --exec command without copying any files
                      (container-path is ignored; use "-" as placeholder)

  The action field is optional; omitting it defaults to "sync".

Options:
  --service <name>           Target compose service name (required)
  --path <spec>              Path spec (repeatable)
  --exec <cmd>               Shell command to run for sync+exec / exec actions
                             (repeatable; all commands run in order per event)
  --interval <seconds>       Polling interval when inotifywait unavailable (default: 2)
  --compose-files <f,f,...>  Comma-separated compose files (default: auto-detected)
  -h, --help                 Show this help

Examples:
  # Sync src into the container and restart the service on every change
  bin/promote watch --service backend \
      --path ./services/be/src:/app/services/be/src:sync+restart

  # Sync prisma schema and regenerate the client inside the container
  bin/promote watch --service backend \
      --path ./services/be/prisma:/app/services/be/prisma:sync+exec \
      --exec "pnpm exec prisma generate"

  # Multiple paths with different actions in a single invocation
  bin/promote watch --service backend \
      --path ./services/be/src:/app/services/be/src:sync \
      --path ./services/be/prisma:/app/services/be/prisma:sync+exec \
      --path ./services/be/pnpm-lock.yaml:-:rebuild \
      --exec "pnpm exec prisma generate"

  # Run linter inside the container whenever src changes (no file copy)
  bin/promote watch --service frontend \
      --path ./services/app/src:-:exec \
      --exec "pnpm run lint"
`,
}
