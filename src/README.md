# Aqua

**Aqua** is Percent Linux's themed frontend for Debian-family package management. It keeps native `.deb` packages, APT repository authentication, dependency resolution, and the dpkg database. Aqua does not introduce a parallel package database or disable signature verification.

## 0.6.2 highlights

- Safer command construction: package names are passed as argument vectors, never interpolated into shell commands.
- Privileged package changes require an interactive confirmation and are previewed before execution. Non-interactive package mutations are refused.
- Package previews and machine-readable progress run with the stable `C` locale.
- Untrusted package metadata shown by Aqua is stripped of terminal control characters.
- User theme preferences are not written as root into a caller-owned home directory.
- Security configuration review, package integrity checks, transaction history, package holds, policy and dependency inspection.
- Debian architecture-aware package builds for common Debian architectures.
- Six themes and the existing cat-powered progress UI remain unchanged.
- Bash, Zsh, and Fish command completions plus a `man aqua` manual page.

## Requirements and compatibility

Aqua targets Debian and Debian-derived distributions that provide APT and dpkg, including distributions such as Ubuntu, Linux Mint, Pop!_OS, Kali, and Raspberry Pi OS. Actual support depends on each derivative's APT version, policy, and packaging conventions; the `aqua doctor` command reports the local environment. Aqua is not intended for RPM, Arch, Alpine, or other non-APT package systems.

Runtime requirements: `apt-get`, `apt-cache`, `apt`, `apt-mark`, `dpkg`; `sudo` is needed for privileged operations when Aqua is not already running as root. A Unicode-capable ANSI terminal is recommended.

## Install

```sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
```

Use the package filename matching your Debian architecture. The build script derives the package architecture from `dpkg --print-architecture` and maps it to Go's target architecture.

## Commands

```sh
aqua help
aqua install htop
aqua remove htop
aqua purge htop
aqua download htop
aqua update
aqua upgrade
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
aqua theme set ocean
aqua art all
aqua doctor
```

### Safety behavior

- Install, remove, purge, upgrade, full-upgrade, autoremove, hold, and unhold require a terminal confirmation.
- Package-changing APT operations show a simulated plan first. If the plan has no package changes, Aqua reports that rather than showing a fake progress animation.
- Package arguments beginning with `-` or containing control line breaks are rejected.
- Aqua does not pass options that disable package authentication, permit unauthenticated packages, or weaken repository signature checks.
- Aqua does not edit repository definitions or signing keys.
- When invoked through `sudo`, Aqua can read the invoking user's theme preference but refuses to write into that user's home as root. Run `aqua theme set ...` without sudo.

### Security review

`aqua security` checks APT's unauthenticated/insecure-repository overrides and source-level `trusted=yes` / `allow-insecure` settings. It is a focused configuration review, not a full security audit. `aqua verify` runs `dpkg --audit` and `dpkg --verify`; verification is limited to checksums recorded by installed packages.

### History

`aqua history [count]` reads the current `/var/log/apt/history.log`. Rotated/compressed history logs are not yet included.

## Shell integration

The Debian package installs optional completion definitions for Bash, Zsh, and Fish in each shell's standard vendor directory. They become available when the matching shell/completion framework is installed and loaded. The package also installs the `aqua(1)` manual page, available with `man aqua`.

## Themes

```sh
aqua theme list
aqua theme set ocean
aqua theme set sakura
aqua theme set sunset
aqua theme set forest
aqua theme set lavender
aqua theme set mono
```

## License and release verification

Aqua is licensed under the MIT License. See `LICENSE` and `debian/copyright`.

Release artifacts can be verified with the SHA256 manifest. The maintainer can create an OpenPGP detached signature using their own private key:

```sh
# Put the source ZIP beside the .deb first.
GPG_KEY_ID="YOUR_KEY_FINGERPRINT" ./sign-release.sh
gpg --verify SHA256SUMS.asc SHA256SUMS
sha256sum --check SHA256SUMS
```

Publish the package, source ZIP, `SHA256SUMS`, and `SHA256SUMS.asc` together. The publisher's public-key fingerprint must be shared through a separate trusted channel. Never upload a private key.

## Build and test

```sh
sudo apt install golang-go build-essential dpkg-dev
go test ./...
go test -race ./...
go vet ./...
./package-deb.sh
```

The build script creates a package for the host's dpkg architecture. Cross-building for a different architecture requires setting up the matching Go toolchain target and a compatible build environment; the script intentionally packages the current host architecture.

## Design

```text
Aqua CLI + terminal UI + diagnostics + theme configuration
                         |
                         v
       Native APT command-line tools and dpkg
                         |
                         v
       Signed repositories, .deb packages, dpkg database
```

Aqua is a frontend, not a replacement for APT's trust model or dpkg's package database. No Aqua repository is configured by this release.

## Current limitations

Aqua 0.6.1 is a community project. It has been built and tested on Debian 13 amd64 in the development environment, but has not been validated on every Debian derivative, architecture, terminal, or package state. It does not yet provide an automatic self-updater, GUI, rollback snapshots, parallel package downloads beyond APT's own transport behavior, or a signed Aqua repository. Use APT directly if a package operation fails or a distribution has custom package-management policy.

## License

MIT. See [LICENSE](LICENSE).
