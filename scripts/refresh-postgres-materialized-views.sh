#!/usr/bin/env bash
set -euo pipefail

# Run only against a newly restored database. libpq reads PGHOST/PGUSER/etc.
search_path="${KXF_RESTORE_SEARCH_PATH:-public}"
if [[ ! "$search_path" =~ ^[A-Za-z_][A-Za-z_0-9]*(,[A-Za-z_][A-Za-z_0-9]*)*$ ]]; then
  exit 2
fi

views=$(psql -AtX -v ON_ERROR_STOP=1 -c "SELECT format('%I.%I',n.nspname,c.relname) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE c.relkind='m' AND NOT c.relispopulated ORDER BY n.nspname,c.relname")
if [[ -z "$views" ]]; then
  exit 0
fi
mapfile -t pending <<< "$views"
log=$(mktemp)
trap 'rm -f "$log"' EXIT

for ((pass=1; pass<=${#pending[@]}; pass++)); do
  next=()
  progress=0
  for view in "${pending[@]}"; do
    if psql -qX -v ON_ERROR_STOP=1 -c "SET search_path TO $search_path; REFRESH MATERIALIZED VIEW $view;" >/dev/null 2>"$log"; then
      ((progress+=1))
    else
      next+=("$view")
    fi
  done
  if ((${#next[@]} == 0)); then
    exit 0
  fi
  if ((progress == 0)); then
    printf 'Materialized view refresh failed / Falha ao atualizar as vistas materializadas: %s\n' "${next[*]}" >&2
    exit 1
  fi
  pending=("${next[@]}")
done
exit 1
