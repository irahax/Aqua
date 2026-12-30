# Aqua

Aqua is a modular package-manager project for Debian-based GNU/Linux systems. Its first backend delegates package transactions to APT and reads installed-package state through dpkg.

## Current foundation

- Rust 2024 application and library.
- APT backend for update, install, remove, purge, upgrade, autoremove, clean, check, search, and show.
- dpkg backend for installed-package inventory and package-database audit.
- Argument-safe process execution: commands are launched directly, never through a shell.
- Privilege escalation through sudo only when a system-changing operation needs it.
- A small domain layer for validating package specifications.
- Unit tests for package validation and dpkg-query output parsing.

This is the initial backend foundation, not yet a replacement for APT's dependency resolver or dpkg's transaction engine. APT remains responsible for resolving dependencies and carrying out package transactions.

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
          └── Debian backend
               ├── AptBackend
               │    └── apt-get / apt-cache
               └── DpkgBackend
                    └── dpkg / dpkg-query

The backend is independent of the terminal presentation layer. The future Aqua TUI can be implemented as a separate adapter without coupling the package-management core to a specific UI framework.

## Current limitations

- Debian/APT is the only implemented backend.
- Package sources, PUR, package downloads, local package files, version pinning, and Aqua-managed repositories are not implemented yet.
- The commands use the host's APT configuration and trust settings.
- Long-running package operations currently use APT's standard terminal output.

## License

MIT
