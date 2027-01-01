// Package completion prints the bash completion of kxf (and its kaxf alias).
package completion

// Bash is the completion script. `kxf promote ...` delegates to the checkout's bin/promote-completion.bash.
const Bash = `# bash completion for kxf (alias kaxf)
_kxf() {
  local cur="${COMP_WORDS[COMP_CWORD]}" first="${COMP_WORDS[1]}"
  COMPREPLY=()
  if [ "$COMP_CWORD" -eq 1 ]; then
    COMPREPLY=( $(compgen -W "auth init run stop dev watch check env context domains bin service self reinstall promote sign desk home version completion help" -- "$cur") )
    return
  fi
  if [ "$first" = env ]; then
    if [ "$COMP_CWORD" -eq 2 ]; then
      COMPREPLY=( $(compgen -W "resolve generate -h --help" -- "$cur") ); return
    elif [ "${COMP_WORDS[2]}" = resolve ]; then
      if [ "${COMP_WORDS[COMP_CWORD-1]}" = --dir ]; then COMPREPLY=( $(compgen -d -- "$cur") )
      elif [[ "$cur" == -* ]]; then COMPREPLY=( $(compgen -W "--dir --browser --no-open -h --help" -- "$cur") )
      else COMPREPLY=( $(compgen -W "$(kxf env resolve __stages 2>/dev/null)" -- "$cur") ); fi
      return
    fi
  fi
  if [ "$first" = domains ]; then
    if [ "${COMP_WORDS[COMP_CWORD-1]}" = --dir ]; then COMPREPLY=( $(compgen -d -- "$cur") )
    elif [ "$COMP_CWORD" -eq 2 ]; then COMPREPLY=( $(compgen -W "list publish retry remove -h --help" -- "$cur") )
    elif [[ "$cur" == -* ]]; then
      local dopts="--dir --stack --kxf --dry-run --yes -h --help"
      [ "${COMP_WORDS[2]}" = publish ] && dopts="$dopts --auto --domain --only --name --health --no-ssl --own-certificates"
      COMPREPLY=( $(compgen -W "$dopts" -- "$cur") )
    fi
    return
  fi
  case "$first" in
    auth|init|run|stop|dev|watch|check|env|context)
      local -a COMP_WORDS=("${COMP_WORDS[0]}" promote "${COMP_WORDS[@]:1}")
      local COMP_CWORD=$((COMP_CWORD+1))
      _kxf
      return ;;
    promote)
      if [ "$COMP_CWORD" -gt 2 ]; then
        case "${COMP_WORDS[2]}" in
          dev) COMPREPLY=( $(compgen -W "--watch -h --help" -- "$cur") ); return ;;
          watch) COMPREPLY=( $(compgen -W "--service --path --exec --interval --compose-files -h --help" -- "$cur") ); return ;;
        esac
      fi
      local home; home=$(kxf home 2>/dev/null)
      if [ -n "$home" ] && [ -f "$home/bin/promote-completion.bash" ]; then
        # shellcheck disable=SC1091
        source "$home/bin/promote-completion.bash"
        COMP_WORDS=(promote "${COMP_WORDS[@]:2}"); COMP_CWORD=$((COMP_CWORD-1))
        if declare -F _promote >/dev/null 2>&1; then _promote; fi
      elif [ "$COMP_CWORD" -eq 2 ]; then
        COMPREPLY=( $(compgen -W "init plan stage promote publish main republish build pull downgrade status stages normalize auth install env declare run stop dev watch check context help" -- "$cur") )
      else
        case "${COMP_WORDS[2]}" in
          auth)
            if [ "$COMP_CWORD" -eq 3 ]; then
              COMPREPLY=( $(compgen -W "create copy setup list ls -h --help" -- "$cur") )
            else
              case "${COMP_WORDS[3]}" in
                setup) COMPREPLY=( $(compgen -W "--force -h --help" -- "$cur") ) ;;
                create|list|ls) COMPREPLY=( $(compgen -W "-h --help" -- "$cur") ) ;;
                copy)
                  if [[ "$cur" == -* ]]; then
                    COMPREPLY=( $(compgen -W "-h --help" -- "$cur") )
                  else
                    local profile user users=""
                    for profile in .kaxf/* .promote/* "$HOME"/.kaxf/* "$HOME"/.promote/*; do
                      [ -d "$profile" ] || continue
                      user="${profile##*/}"
                      case " $users " in *" $user "*) continue ;; esac
                      users="$users $user"
                    done
                    COMPREPLY=( $(compgen -W "$users" -- "$cur") )
                  fi ;;
              esac
            fi ;;
          stages) COMPREPLY=( $(compgen -W "list create remove" -- "$cur") ) ;;
          init) COMPREPLY=( $(compgen -W "--force --config-only -h --help" -- "$cur") ) ;;
          check) COMPREPLY=( $(compgen -W "docker env all -h --help" -- "$cur") ) ;;
          env)
            if [ "$COMP_CWORD" -eq 3 ]; then
              COMPREPLY=( $(compgen -W "generate -h --help" -- "$cur") )
            else
              COMPREPLY=( $(compgen -W "local main dev test prod --force -h --help" -- "$cur") )
            fi ;;
          context)
            case "${COMP_WORDS[3]}" in
              export) COMPREPLY=( $(compgen -W "--bin --include-sensitive --online --verbose -h --help" -- "$cur") ) ;;
              serve) COMPREPLY=( $(compgen -W "--host --port --tunnel -h --help" -- "$cur") ) ;;
              *) COMPREPLY=( $(compgen -W "export serve -h --help" -- "$cur") ) ;;
            esac ;;
          run|stop) COMPREPLY=( $(compgen -W "main deploy infra service all -d --no-logs --build --dev --retry --force-recreate --no-deps -v" -- "$cur") ) ;;
          *) COMPREPLY=( $(compgen -W "--from --to --version --service --dockerhub --with-git --help" -- "$cur") ) ;;
        esac
      fi ;;
    bin)
      local prev="${COMP_WORDS[COMP_CWORD-1]}"
      if [ "$COMP_CWORD" -eq 2 ]; then
        COMPREPLY=( $(compgen -W "$(kxf bin __complete actions 2>/dev/null) --help" -- "$cur") )
        return
      fi
      # control TARGET COMMAND
      if [ "${COMP_WORDS[2]}" = control ]; then
        case "$COMP_CWORD" in
          3) COMPREPLY=( $(compgen -W "$(kxf bin __complete targets 2>/dev/null)" -- "$cur") ) ;;
          4) COMPREPLY=( $(compgen -W "hello status stop reload focus logs" -- "$cur") ) ;;
        esac
        return
      fi
      # After "--" (build --start -- ARGS) the words belong to the binary.
      local w
      for w in "${COMP_WORDS[@]:3:COMP_CWORD-3}"; do [ "$w" = "--" ] && return; done
      case "$prev" in
        -p|--platform|--plataform)
          # Comma-separated lists complete their last element.
          local head="" tail="$cur"
          case "$cur" in *,*) head="${cur%,*},"; tail="${cur##*,}" ;; esac
          COMPREPLY=( $(compgen -P "$head" -W "$(kxf bin __complete platforms 2>/dev/null)" -- "$tail") )
          compopt -o nospace 2>/dev/null
          return ;;
        --mode) COMPREPLY=( $(compgen -W "$(kxf bin __complete modes 2>/dev/null)" -- "$cur") ); return ;;
        --kind) COMPREPLY=( $(compgen -W "$(kxf bin __complete kinds 2>/dev/null)" -- "$cur") ); return ;;
        --jobs) COMPREPLY=( $(compgen -W "1 2 4 8" -- "$cur") ); return ;;
      esac
      local opts="--platform -p --help"
      case "${COMP_WORDS[2]}" in
        install) opts="--build --reinstall --start --mode --jobs --force --help" ;;
        uninstall) opts="--help" ;;
        unlock|control) opts="--help" ;;
        clean) opts="--platform -p --force --help" ;;
        build) opts="--platform -p --jobs --start --force --help" ;;
        release|publish) opts="--platform -p --jobs --no-installer --installer --installer-web --installer-cli --kind --update-immediately --update-on-restart --update-on-demand --force --help" ;;
        installer) opts="--platform -p --jobs --kind --no-installer --installer-web --installer-cli --force --help" ;;
      esac
      # Options already given are not offered again (--platform and --kind repeat);
      # --installer and --no-installer exclude each other. After an --update-* option the
      # targets it applies to are completed like the release targets.
      local given=" ${COMP_WORDS[*]:3:COMP_CWORD-3} " o keep=""
      for o in $opts; do
        case "$o" in -p|--platform|--kind) keep="$keep $o"; continue ;; esac
        [[ "$given" == *" $o "* ]] && continue
        case "$o" in
          --installer|--no-installer) [[ "$given" == *" --installer "* || "$given" == *" --no-installer "* ]] && continue ;;
        esac
        keep="$keep $o"
      done
      opts="$keep"
      [ "${COMP_WORDS[2]}" = build ] && [[ "$given" == *" --start "* ]] && opts="$opts --"
      if [[ "$cur" == -* ]]; then
        COMPREPLY=( $(compgen -W "$opts" -- "$cur") )
      else
        # Targets of the kaxf.yml in the current directory; '*' selects every target. The
        # words after an --update-* option are the targets of that policy: each target takes
        # one policy, so those already given to a policy are not offered again.
        local w mode=release released=" " assigned=" " t list="" skip=""
        for w in "${COMP_WORDS[@]:3:COMP_CWORD-3}"; do
          [ -n "$skip" ] && { skip=""; continue; }
          case "$w" in
            -p|--platform|--plataform|--jobs|--mode|--kind) mode=release; skip=1 ;;
            --update-*) mode=policy ;;
            -*) mode=release ;;
            *) if [ "$mode" = policy ]; then assigned="$assigned$w "; else released="$released$w "; fi ;;
          esac
        done
        local used="$released"
        [ "$mode" = policy ] && used="$assigned"
        for t in $(kxf bin __complete targets 2>/dev/null); do
          [[ "$used" == *" $t "* ]] || list="$list $t"
        done
        COMPREPLY=( $(compgen -W "$list" -- "$cur") )
        [ -z "$cur" ] && [ -n "$list" ] && [ "$mode" = release ] && COMPREPLY+=( "'*'" )
      fi ;;
    service|services)
      local svc="${COMP_WORDS[2]}"
      if [ "$COMP_CWORD" -eq 2 ]; then
        COMPREPLY=( $(compgen -W "list status start stop restart update check logs open control uninstall help" -- "$cur") )
        return
      fi
      case "$svc" in
        list|ls|check|help) return ;;
        control)
          if [ "$COMP_CWORD" -eq 4 ]; then
            COMPREPLY=( $(compgen -W "hello status stop reload focus logs" -- "$cur") ); return
          fi
          [ "$COMP_CWORD" -gt 4 ] && return ;;
        logs)
          if [[ "$cur" == -* ]]; then COMPREPLY=( $(compgen -W "-f -n" -- "$cur") ); return; fi
          [ "${COMP_WORDS[COMP_CWORD-1]}" = "-n" ] && { COMPREPLY=( $(compgen -W "50 200 1000" -- "$cur") ); return; } ;;
        update)
          if [[ "$cur" == -* ]]; then COMPREPLY=( $(compgen -W "--all" -- "$cur") ); return; fi ;;
      esac
      COMPREPLY=( $(compgen -W "$(kxf service __ids 2>/dev/null)" -- "$cur") ) ;;
    self)
      if [ "$COMP_CWORD" -eq 2 ]; then
        COMPREPLY=( $(compgen -W "pull redeploy update --help" -- "$cur") )
      elif [ "$COMP_CWORD" -eq 3 ]; then
        COMPREPLY=( $(compgen -W "--help" -- "$cur") )
      fi ;;
    desk) COMPREPLY=( $(compgen -W "start stop restart status logs" -- "$cur") ) ;;
    reinstall) COMPREPLY=( $(compgen -W "cli desk" -- "$cur") ); [ -z "$cur" ] && COMPREPLY+=( "'*'" ) ;;
    home) COMPREPLY=( $(compgen -W "set" -- "$cur") ) ;;
    completion) COMPREPLY=( $(compgen -W "bash" -- "$cur") ) ;;
    sign) COMPREPLY=( $(compgen -W "--url --product --name --info-url --timestamp-url --root-out --verify --timeout" -- "$cur") ) ;;
  esac
}
complete -F _kxf kxf
complete -F _kxf kaxf
`
