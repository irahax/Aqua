set -l commands install remove purge download search info policy depends rdepends hold unhold update upgrade safe-upgrade full-upgrade autoremove clean check verify security history list repos speed theme art doctor demo help version
complete -c aqua -f -n '__fish_use_subcommand' -a "$commands"
complete -c aqua -n '__fish_seen_subcommand_from theme' -a 'list set reset'
complete -c aqua -n '__fish_seen_subcommand_from set' -a 'ocean sakura sunset forest lavender mono graphite nord espresso mint dracula'
complete -c aqua -n '__fish_seen_subcommand_from speed' -a 'status test apply reset'
complete -c aqua -n '__fish_seen_subcommand_from repos' -l all
complete -c aqua -n '__fish_seen_subcommand_from list' -a '--installed --upgradable --manual --held'
complete -c aqua -n '__fish_seen_subcommand_from history' -a '5 10 20 50'
