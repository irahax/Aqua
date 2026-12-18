# Arch Linux port assessment

## Decision

A separate Arch edition is technically feasible, but Aqua 0.6.2 remains Debian/APT-only. Do not install the Debian package on Arch or route Arch commands through the APT backend.

Pacman is a distinct package-management interface backed by libalpm. Its operations, database queries, repository configuration, transaction lifecycle, hooks, and configuration-file handling differ from APT/dpkg. See the [pacman manual](https://man.archlinux.org/man/pacman.8) and [pacman.conf manual](https://man.archlinux.org/man/pacman.conf.5).

## Recommended architecture

Keep the user-facing Aqua CLI and terminal UI shared, and introduce an explicit backend boundary:

- Backend: package search, info, install/remove, system upgrade, installed-package listing, dependency checks, history, repository inspection, and diagnostics.
- APTBackend: current Debian implementation, retaining APT signature verification and dpkg behavior.
- PacmanBackend: future Arch implementation, using pacman/libalpm semantics and Arch-native configuration.

Backend selection must be based on a validated OS/package-manager probe, with an explicit override only for tests. Never infer support from the distribution name alone.

## Arch command mapping

| Aqua capability | Arch implementation | Notes |
|---|---|---|
| Search | pacman -Ss | Sync database search |
| Package info | pacman -Si / -Qi | Remote and installed metadata |
| Install | pacman -S | Preserve native transaction prompts |
| Remove | pacman -R initially | Decide later whether recursive removal is exposed |
| Update | pacman -Syu | Never perform partial sync with -Sy |
| Installed list | pacman -Q | Query local database |
| Dependencies | pacman -Si / -Qi | Required and optional dependencies differ |
| History | /var/log/pacman.log | Parse defensively; logs may rotate |
| Verify | pacman -Qkk | Report its limitations |
| Repositories | Parse /etc/pacman.conf | Read-only in the first version |

## Safety and compatibility requirements

1. Always use a full system upgrade (pacman -Syu); do not expose partial-upgrade workflows.
2. Keep pacman signature and keyring checks enabled. Aqua must not bypass package signature validation.
3. Preserve pacman transaction prompts and never add --noconfirm to normal operations.
4. Treat .pacnew and .pacsave files as native package-manager behavior; do not overwrite or auto-merge them.
5. Do not silently enable third-party repositories or AUR helpers. AUR support, if ever added, must be a separate opt-in feature with a clear trust boundary.
6. Do not map Debian-only features such as APT performance tuning or apt-mark holds to unrelated Arch settings.
7. Test on clean Arch containers/VMs and rolling-update workflows before publishing an Arch package.

## Packaging plan

Publish a distinct Arch package with a reviewed PKGBUILD; do not reuse the Debian .deb. The package should declare the Go toolchain as a build dependency and pacman as the runtime backend. Initially distribute through an AUR PKGBUILD or GitHub source release; an official repository requires a separate maintainer/repository process.

## Release gate

Arch support is not ready to announce until the backend interface is implemented, command mappings are covered by unit and integration tests, the package builds with makepkg, and install/search/info/upgrade/remove/doctor smoke tests pass on a clean Arch environment.
