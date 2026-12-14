// Package completion prints the bash completion of kxf (and its kaxf alias).
package completion

// Bash is the completion script. `kxf promote ...` delegates to the checkout's bin/promote-completion.bash.
const Bash = `# bash completion for kxf (alias kaxf)
_kxf() {
  local cur="${COMP_WORDS[COMP_CWORD]}" first="${COMP_WORDS[1]}"
  COMPREPLY=()
  if [ "$COMP_CWORD" -eq 1 ]; then
    COMPREPLY=( $(compgen -W "bin reinstall promote sign desk home version completion help" -- "$cur") )
    return
  fi
  case "$first" in
    promote)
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
          stages) COMPREPLY=( $(compgen -W "list create remove" -- "$cur") ) ;;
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
        install) opts="--build --reinstall --mode --help" ;;
        uninstall) opts="--help" ;;
        build) opts="--platform -p --jobs --help" ;;
        release|publish) opts="--platform -p --jobs --installer --installer-web --installer-cli --kind --help" ;;
        installer) opts="--platform -p --jobs --kind --help" ;;
      esac
      if [[ "$cur" == -* ]]; then
        COMPREPLY=( $(compgen -W "$opts" -- "$cur") )
      else
        # Targets of the kaxf.yml in the current directory; '*' selects every target.
        local used=" ${COMP_WORDS[*]:3} " t list=""
        for t in $(kxf bin __complete targets 2>/dev/null); do
          [[ "$used" == *" $t "* ]] || list="$list $t"
        done
        COMPREPLY=( $(compgen -W "$list" -- "$cur") )
        [ -z "$cur" ] && [ -n "$list" ] && COMPREPLY+=( "'*'" )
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
