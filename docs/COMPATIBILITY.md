# Compatibility Matrix

<p><img src="../assets/icons/platform.svg" width="56" alt="Supported platform matrix"></p>

Aqua 0.6.1 is designed for Linux distributions that provide **APT and dpkg**. It is not a cross-platform package manager.

## APT-based distributions

| Distribution | Logo | Relationship to Aqua | 0.6.1 status |
|---|:---:|---|---|
| **Percent Linux (default)** | <img src="../assets/percent-linux.webp" width="30" alt="Percent Linux"> | Primary, first-party target | Target distribution; validation on a published Percent Linux build is pending |
| **Debian 13 amd64** | <img src="https://cdn.simpleicons.org/debian/CE0058" width="30" alt="Debian"> | Upstream base used in development | Development environment validated |
| **Debian 14 Forky (Testing)** | <img src="https://cdn.simpleicons.org/debian/CE0058" width="30" alt="Debian"> | Rolling Debian testing suite | CI build, install, CLI smoke tests, and removal validated on amd64 |
| **Debian Sid (Unstable)** | <img src="https://cdn.simpleicons.org/debian/CE0058" width="30" alt="Debian"> | Rolling Debian development suite | CI build, install, CLI smoke tests, and removal validated on amd64 |
| Ubuntu | <img src="https://cdn.simpleicons.org/ubuntu/E95420" width="30" alt="Ubuntu"> | Debian-derived; APT and dpkg | Expected compatible; not every release has been tested |
| Linux Mint | <img src="https://cdn.simpleicons.org/linuxmint/86BE43" width="30" alt="Linux Mint"> | Ubuntu- or Debian-based editions | Expected compatible when APT and dpkg are available |
| Pop!_OS | <img src="https://cdn.simpleicons.org/popos/48B9C7" width="30" alt="Pop!_OS"> | Ubuntu-based | Expected compatible; not individually certified |
| Kali Linux | <img src="https://cdn.simpleicons.org/kalilinux/268BEE" width="30" alt="Kali Linux"> | Debian-based | Expected compatible; not individually certified |
| Raspberry Pi OS | <img src="https://cdn.simpleicons.org/raspberrypi/C51A4A" width="30" alt="Raspberry Pi OS"> | Debian-based | APT/dpkg family; build for the device architecture |

“Expected compatible” means the distribution has the package-management interfaces Aqua uses. It does **not** mean every version, derivative, repository configuration, or hardware architecture has been tested.

## Package ecosystems Aqua does not support

The table below describes package ecosystems that are not supported by the standard APT/dpkg-based Aqua edition. Aqua also provides a separate edition for NixOS, with its own implementation and documentation.

For installation and usage, see [Aqua for NixOS](../nixos/README.md).

| Operating system / distribution | Logo | Native package system | Status |
|---|:---:|---|---|
| Fedora and RHEL family | <img src="https://cdn.simpleicons.org/fedora/3C6EB4" width="28" alt="Fedora"> | DNF / RPM | Not supported |
| Arch Linux and Manjaro | <img src="https://cdn.simpleicons.org/archlinux/1793D1" width="28" alt="Arch Linux"> | pacman | Not supported |
| Alpine Linux | <img src="https://cdn.simpleicons.org/alpinelinux/0D597F" width="28" alt="Alpine Linux"> | apk | Not supported |
| NixOS | <img src="https://cdn.simpleicons.org/nixos/5277C3" width="28" alt="NixOS"> | Nix | Not supported by the standard APT edition; see the separate NixOS edition |
| openSUSE | <img src="https://cdn.simpleicons.org/opensuse/73BA25" width="28" alt="openSUSE"> | Zypper / RPM | Not supported |
| Windows | <img src="../assets/icons/windows.svg" width="28" alt="Windows"> | Windows package tools | Not supported |
| macOS | <img src="https://cdn.simpleicons.org/apple/777777" width="28" alt="macOS"> | Homebrew / other tools | Not supported |
| FreeBSD | <img src="https://cdn.simpleicons.org/freebsd/AB2B28" width="28" alt="FreeBSD"> | pkg | Not supported |

Do not install Aqua on these systems by replacing, bypassing, or mixing their native package managers.

## Required system tools

Aqua 0.6.1 relies on these native tools:

- `apt-get` — package operations, downloads, update, and upgrade
- `apt` — installed and upgradable package listings
- `apt-cache` — package search, metadata, policy, and dependency information
- `apt-mark` — hold/unhold and manual/held package lists
- `apt-config` — selected APT configuration inspection
- `dpkg` — package database and integrity checks
- `sudo` — privileged execution when Aqua is not already running as root

Run `aqua doctor` to check the required tools and report the current operating system and architectures.

## Architecture notes

### Published 0.6.1 binary

The GitHub release publishes one Debian package:

| Release asset | Architecture |
|---|---|
| `aqua-pm_0.6.1_amd64.deb` | amd64 (x86-64) |

The published package is not compatible with ARM devices, i386, or other architectures.

### Source packaging mappings

The source packaging script contains mappings for these Debian architecture names:

`amd64`, `arm64`, `armhf`, `armel`, `i386`, `ppc64el`, `ppc64`, `s390x`, `riscv64`, `loong64`, `mipsel`, and `mips64el`.

These are build-script mappings, not a promise that prebuilt binaries are published or that every target has passed device-level testing. The build host needs a compatible Go toolchain and packaging environment.

Check the local system:

```sh
dpkg --print-architecture
go version
aqua doctor
```

## Compatibility policy

A new distribution or architecture should be marked as tested only after a repeatable install, read-only command checks, simulated or controlled package operations, removal testing, and review of its APT source layout. Please include distribution version, architecture, and test results when proposing a compatibility update.

See [Installation](INSTALLATION.md) for per-distribution instructions and [Build from source](BUILDING.md) for other supported build mappings.
