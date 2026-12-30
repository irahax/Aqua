<p align="center">
  <img src="assets/aqua-hero.svg" alt="Aqua — choose your release, keep control" width="100%">
</p>

<p align="center">
  <a href="https://github.com/irahax/Aqua/actions/workflows/ci.yml"><img src="https://github.com/irahax/Aqua/actions/workflows/ci.yml/badge.svg" alt="Rust CI"></a>
  <img src="https://img.shields.io/badge/Rust-2024-30271E?style=flat-square&logo=rust&logoColor=E8DCC8" alt="Rust 2024">
  <img src="https://img.shields.io/badge/backend-APT%20%2F%20dpkg-4C4136?style=flat-square" alt="APT and dpkg backend">
  <img src="https://img.shields.io/badge/license-MIT-A51D32?style=flat-square" alt="MIT license">
</p>

<p align="center">
  <strong>A version-aware package manager for Percent Linux and Debian-based systems.</strong>
  <br>
  Choose a release deliberately. Keep package transactions in the hands of APT.
</p>

<p align="center">
  <a href="#overview">Overview</a> &nbsp;·&nbsp;
  <a href="#release-selection">Release selection</a> &nbsp;·&nbsp;
  <a href="#command-reference">Commands</a> &nbsp;·&nbsp;
  <a href="#architecture">Architecture</a> &nbsp;·&nbsp;
  <a href="#build-from-source">Build</a> &nbsp;·&nbsp;
  <a href="#implementation-status">Status</a>
</p>

---

## Overview

Aqua is a Rust-based package-management frontend. It adds explicit version discovery and release-channel selection to Debian package workflows without replacing the tools that already understand the system.

Aqua chooses **which package version to request**. APT still resolves dependencies and performs package transactions; dpkg remains the installed-package database.

<table>
  <tr>
    <td width="33%" valign="top">
      <strong>01 / Version control</strong>
      <p>Inspect indexed versions, accept a recommendation, or request an exact version.</p>
    </td>
    <td width="33%" valign="top">
      <strong>02 / Release channels</strong>
      <p>Choose Stable, Testing, or Unstable when those suites exist in configured APT sources.</p>
    </td>
    <td width="33%" valign="top">
      <strong>03 / Debian-native</strong>
      <p>Keep APT dependency resolution and dpkg package state instead of introducing a second package database.</p>
    </td>
  </tr>
</table>

## Release selection

Run a normal install:

```bash
aqua install firefox
```

Aqua reads the versions visible in configured APT indexes and presents a selectable list. The newest Stable version is recommended when available. If Stable has no indexed version, Aqua falls back to APT's candidate and then to the newest indexed version.

<p align="center">
  <img src="assets/aqua-selector.svg" alt="Illustrative Aqua release selector showing Stable, Testing and Unstable versions" width="100%">
</p>

<p align="center">
  <sub>The graphic above is an illustrative preview. Package versions and repository names shown are sample values, not a live package listing.</sub>
</p>

Choose a channel explicitly:

```bash
aqua install firefox --channel stable
aqua install firefox --channel testing
aqua install firefox --channel unstable
```

Request one exact version:

```bash
aqua install firefox --version 128.0-1
```

Inspect versions without installing:

```bash
aqua versions firefox
```

In an interactive terminal, press **Enter** to accept the recommendation, enter a list number to choose another version, or enter **q** to cancel. When input or output is not a terminal, Aqua uses the recommended version automatically.

### Release channels

| Channel | Role |
|:--|:--|
| **Stable** | Recommended for normal installations. |
| **Testing** | Newer packages undergoing testing. |
| **Unstable** | Development packages and the newest available changes. |

Channel names are resolved from the APT suite and repository information already configured on the machine. Aqua does not silently add package sources or invent repository URLs.

## Command reference

| Command | Purpose |
|:--|:--|
| `aqua update` | Refresh package indexes. |
| `aqua install PACKAGE` | Select a release and install one or more packages. |
| `aqua install PACKAGE --channel CHANNEL` | Select the newest indexed version in a channel. |
| `aqua install PACKAGE --version VERSION` | Install an exact indexed version. |
| `aqua install PACKAGE --simulate` | Preview an installation transaction. |
| `aqua versions PACKAGE` | List indexed versions. |
| `aqua remove PACKAGE` | Remove packages and keep configuration files. |
| `aqua purge PACKAGE` | Remove packages and their configuration files. |
| `aqua upgrade` | Upgrade installed packages. |
| `aqua upgrade --full` | Allow dependency changes, like `apt-get dist-upgrade`. |
| `aqua search QUERY` | Search configured package indexes. |
| `aqua show PACKAGE` | Display package metadata. |
| `aqua list` | List installed packages. |
| `aqua autoremove` | Remove automatically installed packages no longer required. |
| `aqua clean` | Clear downloaded package archives from APT's cache. |
| `aqua check` | Check APT's dependency state. |
| `aqua doctor` | Run APT and dpkg health checks. |

Use `--simulate` with supported system-changing commands to preview the planned operation. APT keeps its normal confirmation behavior; Aqua does not silently add `--yes`.

## Architecture

Aqua keeps its version and channel policy separate from the Debian package-management backend.

<p align="center">
  <img src="assets/aqua-architecture.svg" alt="Aqua execution flow: CLI, Aqua policy, APT transaction layer and dpkg database" width="100%">
</p>

- **CLI and application layer** parse commands and coordinate operations.
- **Version policy** discovers indexed releases, compares Debian versions, and selects an exact package version.
- **APT backend** handles index refresh, dependency resolution, and package transactions.
- **dpkg backend** reads installed-package information and audits the package database.

Commands are launched directly rather than through a shell. Privilege escalation is requested through `sudo` only when a system-changing operation needs it.

## Build from source

### Requirements

- Linux with APT and dpkg.
- Rust 1.85 or newer.
- `sudo` for privileged operations when Aqua is not run as root.

### Build

```bash
git clone https://github.com/irahax/Aqua.git
cd Aqua
cargo build --release
```

Run the test suite and checks:

```bash
cargo test --all-targets
cargo fmt --all -- --check
cargo clippy --all-targets -- -D warnings
```

The built executable is available at `target/release/aqua`.

## Implementation status

The current client includes:

- APT operations for update, install, remove, purge, upgrade, autoremove, clean, check, search, and package details.
- dpkg-backed installed-package listing and database audit.
- Debian-aware version comparison, including epochs and pre-release ordering.
- Version discovery from configured APT indexes.
- Interactive release selection and non-interactive recommendation behavior.
- Stable, Testing, and Unstable channel selection.
- CI checks for formatting, tests, and Clippy.

The following parts are **not deployed yet**:

- Aqua-hosted signed APT repositories and official repository endpoints.
- A retained historical package archive containing older versions and their matching `.deb` files.
- Aqua-managed repository configuration, package downloads, local package-file installation, and PUR integration.
- The planned full-screen TUI. The current version selector is a focused ANSI terminal interface.

Until the Aqua archive is available, Aqua can select only versions present in the machine's configured APT indexes. It cannot restore an upstream version that those repositories no longer publish.

See [the release-channel and repository contract](docs/release-channels.md) for the intended signed-repository model and historical-version requirements.

## License

Aqua is released under the [MIT License](LICENSE).
