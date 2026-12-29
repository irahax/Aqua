# Aqua

**Aqua** is Percent Linux's themed frontend for Debian-family package management. It keeps native .deb packages, APT repository authentication, dependency resolution, and the dpkg database. Aqua does not introduce a parallel package database or disable signature verification.

## 0.6.2 development highlights

- Safer command construction: package names are passed as argument vectors, never interpolated into shell commands.
- Privileged package changes require an interactive confirmation and are previewed before execution. Non-interactive package mutations are refused.
- Package previews and machine-readable progress run with the stable C locale.
- Untrusted package metadata shown by Aqua is stripped of terminal control characters.
- User theme preferences are not written as root into a caller-owned home directory.
- Fixed handling of short APT error-status records.
- Added Graphite, Nord, Espresso, Mint, and Dracula themes, plus aqua theme reset.
- Bash, Zsh, and Fish command completions plus a man aqua manual page.

## Requirements and compatibility

Aqua 0.6.2 remains APT/dpkg-only. It targets Debian and Debian-derived distributions that provide APT and dpkg. Arch support is being assessed separately and is not implemented in this development snapshot.

Runtime requirements: apt-get, apt-cache, apt, apt-mark, dpkg; sudo is needed for privileged operations when Aqua is not already running as root. A Unicode-capable ANSI terminal is recommended.

## Install

Build locally with the package script. It produces a Debian package for the host architecture.

## Commands

```sh
aqua help
aqua install htop
aqua remove htop
aqua purge htop
aqua download htop
aqua update
aqua upgrade
aqua safe-upgrade
aqua full-upgrade
aqua autoremove
aqua clean
aqua search terminal
aqua info htop
aqua policy htop
aqua depends htop
aqua rdepends htop
aqua list --installed
aqua list --upgradable
aqua list --manual
aqua list --held
aqua hold package
aqua unhold package
aqua check
aqua verify
aqua security
aqua history
aqua history 20
aqua repos
aqua repos --all
aqua speed test
aqua theme list
aqua theme set nord
aqua theme reset
aqua art all
aqua doctor
```

### Safety behavior

- Install, remove, purge, upgrade, safe-upgrade, full-upgrade, autoremove, hold, and unhold require a terminal confirmation.
- Package-changing APT operations show a simulated plan first. If the plan has no package changes, Aqua reports that rather than showing a fake progress animation.
- `aqua upgrade` runs APT's full upgrade resolver (`dist-upgrade`) so dependency transitions do not silently hold packages back; any proposed removals are shown in the preview and require confirmation. Use `aqua safe-upgrade` for the conservative `apt-get upgrade` behavior, which never removes packages but may keep some upgrades back.
- Package arguments beginning with a dash or containing control line breaks are rejected.
- Aqua does not pass options that disable package authentication, permit unauthenticated packages, or weaken repository signature checks.
- Aqua does not edit repository definitions or signing keys.
- When invoked through sudo, Aqua can read the invoking user's theme preference but refuses to write into that user's home as root. Run aqua theme set ... without sudo.

### Security review

aqua security checks APT's unauthenticated/insecure-repository overrides and source-level trusted=yes / allow-insecure settings. It is a focused configuration review, not a full security audit. aqua verify runs dpkg --audit and dpkg --verify; verification is limited to checksums recorded by installed packages.

### History

aqua history [count] reads the current /var/log/apt/history.log. Rotated/compressed history logs are not yet included.

## Themes

```sh
aqua theme list
aqua theme set ocean
aqua theme set sakura
aqua theme set sunset
aqua theme set forest
aqua theme set lavender
aqua theme set mono
aqua theme set graphite
aqua theme set nord
aqua theme set espresso
aqua theme set mint
aqua theme set dracula
aqua theme reset
```

## Build and test

```sh
go test ./...
go test -race ./...
go vet ./...
bash ./package-deb.sh
```

Arch is a separate future port, not a supported target for this source snapshot. See the repository's docs/ARCH-PORT.md assessment.

## License

MIT. See LICENSE.
