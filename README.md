# Aqua

Aqua is a powerful, Rust-based package manager for Percent Linux and Debian-based GNU/Linux systems. Its interface and visual identity follow Percent's dark palette with a restrained red accent. Aqua is designed as a serious system tool: compact output, explicit operations, and predictable package selection.

## Current foundation

- Rust 2024 application and library.
- APT backend for update, install, remove, purge, upgrade, autoremove, clean, check, search, and show.
- dpkg backend for installed-package inventory and package-database audit.
- Argument-safe process execution: commands are launched directly, never through a shell.
- Privilege escalation through sudo only when a system-changing operation needs it.
- Debian-aware version comparison, including epochs and pre-release ordering.
- Version discovery from configured APT indexes.
- Interactive version selection with a recommended release.
- Stable, Testing, and Unstable channel selection.
- A focused terminal renderer using Percent's dark brown palette and red accent.

APT remains responsible for dependency resolution and carrying out package transactions. Aqua selects the requested version and passes an exact package selector to APT.

## Release channels and versions

Aqua recognizes three release channels:

- stable: the recommended channel for normal installations.
- testing: newer packages undergoing testing.
- unstable: the newest development packages.

Run a normal install:

    aqua install firefox

Aqua lists the versions available in configured APT repositories, groups them by channel, and marks a recommended version. The latest Stable version is preferred; if no Stable version is available, Aqua uses APT's candidate, then the newest indexed version. Press Enter to accept the recommendation, enter a number to choose another release, or q to cancel.

Use a channel directly:

    aqua install firefox --channel stable
    aqua install firefox --channel testing
    aqua install firefox --channel unstable

Install an exact version:

    aqua install firefox --version 128.0-1

Inspect the available versions:

    aqua versions firefox

When standard input is not an interactive terminal, Aqua selects the recommended version automatically. Use --version or --channel to make non-interactive installs explicit.

Channel names are resolved from the suite names exposed by APT. Configure the corresponding signed APT sources on the system before using a channel. Aqua does not add untrusted sources or invent repository URLs.

## Repository and archive status

The client-side channel and version-selection logic is implemented. It reads versions exposed by the configured APT indexes through apt-cache madison and delegates exact-version installation to APT.

The complete Aqua-hosted historical archive is not deployed yet. To make every retained upstream release selectable, the Aqua repository service must publish retained package versions in its signed indexes and keep the matching .deb files available. Official repository endpoints and signing-key details must be defined before those sources can be enabled. Until then, Aqua can select only versions present in the system's configured APT indexes.

See docs/release-channels.md for the repository publishing contract and channel behavior.

## Requirements

- Linux with APT and dpkg installed.
- Rust 1.85 or newer.
- sudo for privileged operations when Aqua is not run as root.

## Build

    cargo build
    cargo test
    cargo run -- --help

## Commands

    aqua update
    aqua install ripgrep
    aqua install ripgrep --channel stable
    aqua install ripgrep --version 14.1.0-1
    aqua versions ripgrep
    aqua install ripgrep fd --simulate
    aqua remove ripgrep
    aqua purge ripgrep
    aqua upgrade
    aqua upgrade --full
    aqua search "text editor"
    aqua show ripgrep
    aqua list
    aqua autoremove
    aqua autoremove --purge
    aqua clean
    aqua check
    aqua doctor

APT keeps its normal confirmation behavior. Aqua does not silently add --yes.

## Architecture

    CLI
     └── Application layer
          ├── Version discovery and selection
          ├── Release channel policy
          └── Debian backend
               ├── AptBackend
               │    └── apt-get / apt-cache
               └── DpkgBackend
                    └── dpkg / dpkg-query

The terminal presentation layer is kept separate from the package-management core. The current selector is deliberately lightweight; it can later be replaced by the selected Rust TUI framework without changing version discovery or installation logic.

## Current limitations

- Debian/APT is the only implemented backend.
- Version history is limited to versions published in configured APT indexes. APT does not expose upstream releases that repositories have removed from their indexes.
- Aqua's own signed repositories, retained .deb archive, repository publisher, and official endpoints are not deployed yet.
- PUR, package downloads, local package files, and Aqua-managed repository configuration are not implemented.
- The commands use the host's APT configuration and trust settings.
- Long-running package operations currently use APT's standard terminal output.

## License

MIT
