package promote

const contextHelp = `Export implementation context for AI tools.

Usage: bin/promote context export [--bin] [--include-sensitive] [--online] [--verbose]
       bin/promote context serve [--host 127.0.0.1] [--port 8788] [--tunnel]

The command reads context_export from promote.yml and creates bounded text
volumes and/or a ZIP preserving the selected project paths, plus README.md and
guides for CLI, mechanical, junior, pleno and senior authors in its configured
output_dir. README.md and all five guides are
always published, including when only the zip format is selected. Use
--bin to include the textual contents of bin/. Binary files are always ignored.
Declare ` + "`" + `context_export.formats` + "`" + ` in promote.yml to publish one or both of
` + "`" + `text` + "`" + ` and ` + "`" + `zip` + "`" + `. The ZIP contains the selected original source files in their
project-relative structure; each package also includes the Linux ELF binary
` + "`" + `re-export-context` + "`" + `, which can be opened directly or run from a terminal.
Use --verbose to show each file handled. It does not require Docker.
Use ` + "`" + `context serve` + "`" + ` on the project host to generate a safe context package on
each authenticated GET. ` + "`" + `--online` + "`" + ` starts a temporary Cloudflare Quick Tunnel,
requires no Cloudflare account and prints its link and access token. It remains
available only while the command is running.
`
