// Package completion prints the bash completion of kxf (and its kaxf alias).
package completion

// Bash is the completion script. `kxf promote ...` delegates to the checkout's bin/promote-completion.bash.
const Bash = `# bash completion for kxf (alias kaxf)
_kxf() {
  local cur="${COMP_WORDS[COMP_CWORD]}" first="${COMP_WORDS[1]}"
  COMPREPLY=()
  if [ "$COMP_CWORD" -eq 1 ]; then
    COMPREPLY=( $(compgen -W "promote sign desk home version completion help" -- "$cur") )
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
      fi ;;
    desk) COMPREPLY=( $(compgen -W "start stop restart status logs" -- "$cur") ) ;;
    home) COMPREPLY=( $(compgen -W "set" -- "$cur") ) ;;
    completion) COMPREPLY=( $(compgen -W "bash" -- "$cur") ) ;;
    sign) COMPREPLY=( $(compgen -W "--url --product --name --info-url --timestamp-url --root-out --verify --timeout" -- "$cur") ) ;;
  esac
}
complete -F _kxf kxf
complete -F _kxf kaxf
`
