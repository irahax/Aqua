_aqua_completions() {
    local cur prev commands
    COMPREPLY=()
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    commands="install remove purge download search info policy depends rdepends hold unhold update upgrade safe-upgrade full-upgrade autoremove clean check verify security history list repos speed theme art doctor demo help version"

    case "$prev" in
        theme) COMPREPLY=( $(compgen -W "list set reset" -- "$cur") ); return ;;
        set) COMPREPLY=( $(compgen -W "ocean sakura sunset forest lavender mono graphite nord espresso mint dracula" -- "$cur") ); return ;;
        speed) COMPREPLY=( $(compgen -W "status test apply reset" -- "$cur") ); return ;;
        repos) COMPREPLY=( $(compgen -W "--all" -- "$cur") ); return ;;
        list) COMPREPLY=( $(compgen -W "--installed --upgradable --manual --held" -- "$cur") ); return ;;
        history) COMPREPLY=( $(compgen -W "5 10 20 50" -- "$cur") ); return ;;
    esac

    if [[ $COMP_CWORD -eq 1 ]]; then
        COMPREPLY=( $(compgen -W "$commands" -- "$cur") )
    fi
}
complete -F _aqua_completions aqua
