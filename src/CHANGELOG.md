# Changelog

## 0.6.2 — Development

- Added Graphite, Nord, Espresso, Mint, and Dracula themes.
- Added aqua theme reset to restore the default Ocean theme.
- Fixed short APT status error records so progress reports the actual error.
- Added an Arch Linux port assessment; Arch support is not included yet.
- Made `aqua upgrade` use the full APT upgrade resolver with a simulated plan and interactive confirmation.
- Added `aqua safe-upgrade` for the conservative no-removal upgrade mode.
- Added regression tests, shell completions, and manual-page guidance for both upgrade policies.

## 0.6.1

- Removed non-English interface text and standardized all user-facing output in English.
- Updated product attribution for Percent Linux and IrahaX.
- Refined package metadata, documentation, help output, and release packaging.
- Updated automated attribution checks and retained terminal-input safety tests.
- Hardened terminal sanitization against carriage-return and bidirectional text controls.
- Rejected terminal-control characters in package and query arguments.
- Renamed the Debian binary package to `aqua-pm` and refreshed package metadata.
- Added an OpenPGP detached-signature workflow for release checksums.


## 0.5.0

- Hardened user preference handling: privileged Aqua runs may read a caller's theme but never write into that user's home; theme changes must run unprivileged.
- Added `LC_ALL=C` for machine-parsed package previews and status handling.
- Sanitized terminal control characters from package metadata displayed by Aqua.
- Added package download, policy, dependency, reverse-dependency, hold/unhold, dependency check, package verification, security review, and transaction history commands.
- Added installed/upgradable/manual/held package list filters.
- Expanded `doctor` with distribution and dpkg architecture detection; sudo is optional when already root.
- Made Debian package architecture selection dynamic for amd64, arm64, armhf, i386, ppc64el, s390x, riscv64, and loong64.
- Added race-test and vet targets and reproducible build flags.
- Added Bash, Zsh, and Fish completions plus a `man aqua` manual page.
- Fixed TTY detection so character devices such as `/dev/null` are not mistaken for interactive terminals; non-interactive package mutations are refused.

## 0.4.0

- Added first-run welcome, six themes, terminal-sized panels, cat progress marker, and grouped help.

## Security and maintenance notes

Aqua does not sandbox package maintainer scripts. Repository signatures and package authentication remain the responsibility of the host distribution's APT configuration. The new security command is a focused configuration check and must not be interpreted as a full security certification.
