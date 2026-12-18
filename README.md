<!-- Aqua Package Manager | Independent project by IrahaX | Primary target: Percent Linux -->

<p align="center">
  <img src="assets/munchy.webp" alt="Munchy, the Aqua mascot, peeking out of a cardboard box" width="245">
</p>

<h1 align="center">Aqua Package Manager</h1>

<p align="center">
  <strong>A friendlier command line for APT.</strong><br>
  A polished, themeable package-management frontend for Debian-family GNU/Linux.
</p>

<p align="center">
  <a href="https://github.com/irahax/Aqua/releases"><img alt="Latest release" src="https://img.shields.io/github/v/release/irahax/Aqua?display_name=tag&style=flat-square&color=2563eb"></a>
  <a href="LICENSE"><img alt="MIT License" src="https://img.shields.io/github/license/irahax/Aqua?style=flat-square&color=15803d"></a>
</p>
<p align="center">
  <img alt="Written in Go" src="https://img.shields.io/badge/Go-00ADD8?style=flat-square&logo=go&logoColor=white">
  <img alt="APT and dpkg" src="https://img.shields.io/badge/APT%20%2B%20dpkg-2563eb?style=flat-square&logo=debian&logoColor=white">
</p>

<p align="center">
  <a href="#what-is-aqua">Overview</a> ·
  <a href="#install-aqua">Install</a> ·
  <a href="#supported-systems">Platforms</a> ·
  <a href="#command-center">Commands</a> ·
  <a href="#configuration">Configuration</a> ·
  <a href="docs/README.md">Wiki</a> ·
  <a href="#security-and-trust">Security</a>
</p>

---

## <img src="assets/icons/info.svg" width="28" height="28" alt=""> What is Aqua?

**Aqua** is an independent package-management frontend created by **IrahaX** for **Percent Linux**. It brings a polished terminal interface, useful package tools, system diagnostics, six color themes, and the Munchy mascot to Linux systems that use APT and dpkg.

Aqua works with the package manager already installed on the system. It keeps native Debian packages, APT repositories, dependency resolution, repository authentication, and the dpkg database. It does **not** create a second package database or replace APT.

> **The principle:** make everyday package management easier to understand without hiding the native tools or the changes they are about to make.

## <img src="assets/icons/install.svg" width="28" height="28" alt=""> Install Aqua

The fastest way to try Aqua is to install the Debian package from the official GitHub release. Aqua 0.6.1 provides amd64 (x86-64) packages for Debian 13, Debian Forky (Testing), and Debian Sid (Unstable). The Forky and Sid builds are published separately as a **pre-release** because they target rolling Debian suites.

### 1. Download the package

<a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-pm_0.6.1_amd64.deb"><img alt="Download Aqua 0.6.1 for amd64" src="https://img.shields.io/badge/DOWNLOAD-AQUA_0.6.1_AMD64-2563eb?style=for-the-badge&logo=debian&logoColor=white"></a>

You can also open the <a href="https://github.com/irahax/Aqua/releases/tag/v0.6.1">stable 0.6.1 release</a> to download the source archive, checksum manifest, signature, and public key.

### Debian Forky (Testing) and Sid (Unstable)

Prebuilt amd64 packages are available from the dedicated <a href="https://github.com/irahax/Aqua/releases/tag/v0.6.1-debian-rolling">Debian Rolling Builds release</a>. These builds passed the Forky/Sid CI pipeline, including Go tests, race tests, vet, package build, installation, CLI smoke tests, and package removal.

| Debian suite | Package |
|---|---|
| Forky (Testing) | <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1-debian-rolling/aqua-pm_0.6.1_forky_amd64.deb">aqua-pm_0.6.1_forky_amd64.deb</a> |
| Sid (Unstable) | <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1-debian-rolling/aqua-pm_0.6.1_sid_amd64.deb">aqua-pm_0.6.1_sid_amd64.deb</a> |

Download the package matching your Debian suite, then install it with the same APT command shown below. These rolling builds are **amd64 only**. Verify downloaded files against the <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1-debian-rolling/SHA256SUMS">rolling-build SHA256SUMS</a> manifest.

### 2. Install with APT

Open a terminal in the folder where the package was downloaded:

~~~sh
sudo apt install ./aqua-pm_0.6.1_amd64.deb
~~~

APT will display its package plan. Review the proposed changes before confirming.

### 3. Check the installation

~~~sh
aqua version
aqua doctor
aqua help
~~~

To choose a theme:

~~~sh
aqua theme set ocean
~~~

Run theme commands as your normal user. Do not use sudo for personal theme settings.

### Remove Aqua

Use the native package manager:

~~~sh
sudo apt remove aqua-pm
~~~

This removes Aqua. It does not remove APT, dpkg, or other packages from the operating system.


## <img src="assets/icons/platform.svg" width="28" height="28" alt=""> Supported systems

Aqua 0.6.1 targets Linux distributions that provide **APT and dpkg**. Compatibility depends on the distribution's package-tool versions, repository configuration, policies, and CPU architecture.

### APT-based distributions

| Distribution | Logo | Compatibility status |
|---|:---:|---|
| **Percent Linux (default)** | <img src="assets/percent-linux.webp" width="28" alt="Percent Linux"> | Primary target; final distribution validation pending |
| **Debian 13 (Trixie)** | <img src="https://cdn.simpleicons.org/debian/CE0058" width="28" alt="Debian"> | Validated on amd64 |
| **Debian Forky (Testing)** | <img src="https://cdn.simpleicons.org/debian/CE0058" width="28" alt="Debian"> | CI build, install, CLI smoke tests, and removal passed on amd64 |
| **Debian Sid (Unstable)** | <img src="https://cdn.simpleicons.org/debian/CE0058" width="28" alt="Debian"> | CI build, install, CLI smoke tests, and removal passed on amd64 |
| Ubuntu | <img src="https://cdn.simpleicons.org/ubuntu/E95420" width="28" alt="Ubuntu"> | Expected compatible; not every release tested |
| Linux Mint | <img src="https://cdn.simpleicons.org/linuxmint/86BE43" width="28" alt="Linux Mint"> | Expected compatible when APT and dpkg are available |
| Pop!_OS | <img src="https://cdn.simpleicons.org/popos/48B9C7" width="28" alt="Pop!_OS"> | Expected compatible; not individually certified |
| Kali Linux | <img src="https://cdn.simpleicons.org/kalilinux/268BEE" width="28" alt="Kali Linux"> | Expected compatible; not individually certified |
| Raspberry Pi OS | <img src="https://cdn.simpleicons.org/raspberrypi/C51A4A" width="28" alt="Raspberry Pi"> | APT/dpkg family; build for the device architecture |

**Read the status carefully:** Forky and Sid were tested in amd64 Debian suite containers through the repository's rolling CI workflow. This validates the tested package build and CLI lifecycle; it is not a claim of testing every hardware configuration or every future snapshot. Ubuntu, Mint, Pop!_OS, Kali, and Raspberry Pi OS remain expected-compatible rather than individually certified.

### Systems that use a different package manager

Aqua is not a universal package manager. It does not currently support these package ecosystems:

| Distribution family | Logo | Native package system | Aqua 0.6.1 |
|---|:---:|---|---|
| Fedora / RHEL family | <img src="https://cdn.simpleicons.org/fedora/3C6EB4" width="26" alt="Fedora"> | DNF / RPM | Not supported |
| Arch Linux / Manjaro | <img src="https://cdn.simpleicons.org/archlinux/1793D1" width="26" alt="Arch Linux"> | pacman | Not supported |
| Alpine Linux | <img src="https://cdn.simpleicons.org/alpinelinux/0D597F" width="26" alt="Alpine Linux"> | apk | Not supported |
| NixOS | <img src="https://cdn.simpleicons.org/nixos/5277C3" width="26" alt="NixOS"> | Nix | Not supported |
| openSUSE | <img src="https://cdn.simpleicons.org/opensuse/73BA25" width="26" alt="openSUSE"> | Zypper / RPM | Not supported |
| Windows | <img src="assets/icons/windows.svg" width="26" alt="Windows"> | Windows package tools | Not supported |
| macOS | <img src="https://cdn.simpleicons.org/apple/777777" width="26" alt="Apple"> | Homebrew / other tools | Not supported |
| FreeBSD | <img src="https://cdn.simpleicons.org/freebsd/AB2B28" width="26" alt="FreeBSD"> | pkg | Not supported |

Do not install Aqua on these systems by mixing it with or replacing their native package managers.

### CPU architectures

The published 0.6.1 Debian package is **amd64 only**. The source packaging script contains mappings for the following Debian architecture names:

~~~text
amd64   arm64   armhf   armel   i386
ppc64el ppc64   s390x   riscv64 loong64
mipsel  mips64el
~~~

These are source-build mappings, not a promise that prebuilt binaries are published or that every target has passed device-level testing. Check your architecture with:

~~~sh
dpkg --print-architecture
~~~

If your system is not amd64, follow the <a href="docs/BUILDING.md">Build from Source guide</a> and test the resulting package on the target device.

### At a glance

| | |
|---|---|
| **Project** | Aqua Package Manager |
| **Maintainer** | IrahaX |
| **Primary distribution** | Percent Linux (default target) |
| **Package ecosystem** | APT and dpkg |
| **Implementation** | Go |
| **Current release** | 0.6.1 |
| **Published binaries** | Debian 13, Forky, and Sid packages for amd64 |

## <img src="assets/icons/package.svg" width="28" height="28" alt=""> What Aqua can do

| Feature area | Included in 0.6.1 |
|---|---|
| Package operations | Install, remove, purge, download, search, inspect, hold, and unhold |
| System maintenance | Update indexes, upgrade, full-upgrade, autoremove, and clean |
| Package inspection | Installed/upgradable/manual/held lists, policy, dependencies, reverse dependencies |
| Diagnostics | System requirements, dependency checks, dpkg audit, selected APT trust checks |
| Repository visibility | Read active and disabled APT sources |
| Package history | Read recent transactions from the current APT history log |
| Download profile | Repository latency test and optional APT retry/language profile |
| Personalization | Six saved terminal themes |
| Shell integration | Bash, Zsh, and Fish completion files |
| Documentation | Manual page, command reference, troubleshooting, installation, and build guides |

## <img src="assets/icons/terminal.svg" width="28" height="28" alt=""> Command center

Run <code>aqua help</code> for the built-in terminal guide. The full command list is available in the <a href="docs/COMMANDS.md">Command Reference</a>.

### Package operations

~~~sh
aqua install htop
aqua remove htop
aqua purge htop
aqua download htop
aqua search terminal
aqua info htop
aqua policy htop
aqua depends htop
aqua rdepends htop
~~~

### Lists and package marks

~~~sh
aqua list
aqua list --installed
aqua list --upgradable
aqua list --manual
aqua list --held

aqua hold package-name
aqua unhold package-name
~~~

### System maintenance

~~~sh
aqua update
aqua upgrade
aqua full-upgrade
aqua dist-upgrade
aqua autoremove
aqua clean
aqua check
aqua verify
~~~

### Repositories, security, and history

~~~sh
aqua repos
aqua repos --all
aqua repositories
aqua security
aqua history
aqua history 25
~~~

The history count can be from 1 to 100. Version 0.6.1 reads the current <code>/var/log/apt/history.log</code>; rotated and compressed logs are not included.

### Download profile

~~~sh
aqua speed
aqua speed status
aqua speed test
aqua speed apply
aqua speed reset
~~~

The optional profile skips translated package-description indexes and configures APT retries. It does not increase network throughput or change downloaded package contents.

### Themes and Munchy

~~~sh
aqua theme list
aqua theme set ocean
aqua theme set sakura
aqua theme set sunset
aqua theme set forest
aqua theme set lavender
aqua theme set mono

aqua art
aqua art all
aqua ascii
aqua demo
~~~

| Theme | Palette |
|---|---|
| <img src="assets/icons/theme-ocean.svg" width="24" alt="Ocean theme"> **Ocean** | Percent Linux blues, cyan, and ice |
| <img src="assets/icons/theme-sakura.svg" width="24" alt="Sakura theme"> **Sakura** | Soft pink, rose, and lavender |
| <img src="assets/icons/theme-sunset.svg" width="24" alt="Sunset theme"> **Sunset** | Warm orange, coral, and gold |
| <img src="assets/icons/theme-forest.svg" width="24" alt="Forest theme"> **Forest** | Emerald, mint, and green |
| <img src="assets/icons/theme-lavender.svg" width="24" alt="Lavender theme"> **Lavender** | Violet, periwinkle, and lilac |
| <img src="assets/icons/theme-mono.svg" width="24" alt="Mono theme"> **Mono** | Clean grayscale with a small accent |

Change your theme as a regular user, without sudo:

~~~sh
aqua theme set ocean
~~~

### System diagnostics

~~~sh
aqua doctor
aqua version
aqua help
~~~

## <img src="assets/icons/wiki.svg" width="28" height="28" alt=""> Aqua Wiki and documentation

The project wiki is version-controlled in the repository under <code>docs/</code>. It is intended to be the searchable reference for users, contributors, distribution maintainers, and people building Percent Linux.

| Guide | What you will find |
|---|---|
| <a href="docs/README.md">Wiki home</a> | Start page, documentation map, support-report checklist |
| <a href="docs/INSTALLATION.md">Installation</a> | Percent Linux, Debian, Ubuntu, Mint, Pop!_OS, Kali, Raspberry Pi OS, architecture and verification |
| <a href="docs/COMPATIBILITY.md">Compatibility matrix</a> | APT-based distributions, unsupported ecosystems, CPU architectures, test status |
| <a href="docs/COMMANDS.md">Command reference</a> | Syntax, options, aliases, behavior, examples, and safety notes |
| <a href="docs/WORKFLOWS.md">Practical workflows</a> | First run, package discovery, upgrades, holds, repository checks, and removal |
| <a href="docs/CONFIGURATION.md">Configuration</a> | Theme preferences, XDG paths, and Aqua's optional APT profile |
| <a href="docs/ARCHITECTURE.md">Architecture</a> | Runtime flow, external tools, source layout, trust boundaries |
| <a href="docs/TROUBLESHOOTING.md">Troubleshooting</a> | Common failures, diagnostic commands, architecture mismatches, and safe next steps |
| <a href="docs/BUILDING.md">Build from source</a> | Go toolchain, tests, local builds, Debian packaging |
| <a href="docs/SECURITY.md">Security model</a> | APT trust, privilege boundaries, release verification, limitations |
| <a href="docs/FAQ.md">FAQ</a> | Frequently asked questions and current release limitations |

For support, start with <code>aqua doctor</code>, read the <a href="docs/TROUBLESHOOTING.md">Troubleshooting guide</a>, then search or open a <a href="https://github.com/irahax/Aqua/issues">GitHub issue</a>. Include the Aqua version, distribution, architecture, exact command, and full error output. Remove tokens, passwords, private repository URLs, and personal data before posting logs.

## <img src="assets/icons/shield.svg" width="28" height="28" alt=""> Security and trust

Aqua is designed to work with the host's package-management security model:

- Package-changing APT operations show a simulated plan and require interactive confirmation.
- Hold and unhold operations also require interactive confirmation.
- Package mutations are refused when standard input is not a terminal.
- Package names are passed as process arguments rather than interpolated into shell command strings.
- Terminal control characters in untrusted package metadata are sanitized before display.
- APT repository authentication and package signature checks remain controlled by the host system.
- Aqua 0.6.1 does not configure a third-party Aqua repository or replace system signing keys.

**Important limitations:** Aqua is not a sandbox for package maintainer scripts. <code>aqua security</code> is a focused configuration review, not a full security scanner. <code>aqua verify</code> runs dpkg checks and is limited to checksums recorded by installed packages. Read the <a href="docs/SECURITY.md">Security Model</a>.

## <img src="assets/icons/tools.svg" width="28" height="28" alt=""> Configuration

Aqua keeps its personal preference file separate from system package configuration.

| Setting | Location | Purpose |
|---|---|---|
| User theme | <code>~/.config/aqua/config.json</code> (or <code>$XDG_CONFIG_HOME/aqua/config.json</code>) | Saves the selected theme |
| Optional APT profile | <code>/etc/apt/apt.conf.d/90aqua-performance</code> | Stores Aqua's download-index/retry settings |

Aqua reads APT source files but does not edit them. Read <a href="docs/CONFIGURATION.md">Configuration</a> for exact behavior and reset instructions.

## <img src="assets/icons/build.svg" width="28" height="28" alt=""> Build and test

The Aqua 0.6.1 Go source and Debian packaging scripts are included in the **clean-source ZIP** attached to the release. The current `main` branch contains the documentation, branding assets, and release metadata; it does not yet contain the Go source tree. Download and extract the source archive before running these commands.

~~~sh
unzip aqua-pm-0.6.1-clean-source.zip
cd aqua-pm-0.6.1

sudo apt install golang-go build-essential dpkg-dev

go test ./...
go test -race ./...
go vet ./...

./package-deb.sh
~~~

The package script runs tests and vet before compiling and staging a Debian package for the build host's dpkg architecture. Read <a href="docs/BUILDING.md">Build from Source</a> before attempting another architecture.

## <img src="assets/icons/info.svg" width="28" height="28" alt=""> How Aqua works

~~~text
                   Aqua CLI
        commands · terminal UI · diagnostics
                       |
                       v
            Native APT command tools
                       |
                       v
        dpkg database · Debian packages
                       |
                       v
       Distribution-configured signed sources
~~~

Aqua provides the interface and selected diagnostics. APT remains responsible for repository authentication, dependency resolution, package transport, and package operations; dpkg remains the package database.

## <img src="assets/icons/download.svg" width="28" height="28" alt=""> Release downloads

**Stable release: <a href="https://github.com/irahax/Aqua/releases/tag/v0.6.1">Aqua 0.6.1</a>**

**Debian rolling builds (pre-release): <a href="https://github.com/irahax/Aqua/releases/tag/v0.6.1-debian-rolling">Aqua 0.6.1 — Debian Rolling Builds</a>**

| File | Description |
|---|---|
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-pm_0.6.1_amd64.deb">Debian 13 package</a> | Published amd64 binary |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1-debian-rolling/aqua-pm_0.6.1_forky_amd64.deb">Debian Forky package</a> | Testing, amd64 |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1-debian-rolling/aqua-pm_0.6.1_sid_amd64.deb">Debian Sid package</a> | Unstable, amd64 |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1-debian-rolling/SHA256SUMS">Rolling SHA256SUMS</a> | Checksums for Forky and Sid packages |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-pm-0.6.1-clean-source.zip">Clean source</a> | Source archive |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/SHA256SUMS">SHA256SUMS</a> | Checksum manifest |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/SHA256SUMS-1.asc">SHA256SUMS-1.asc</a> | Detached OpenPGP signature |
| <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-public-key.asc">aqua-public-key.asc</a> | Maintainer's public key |

### Verify release integrity

For a stronger supply-chain check, download these files from the <a href="https://github.com/irahax/Aqua/releases/tag/v0.6.1">official release</a>:

- <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-pm_0.6.1_amd64.deb">aqua-pm_0.6.1_amd64.deb</a>
- <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/SHA256SUMS">SHA256SUMS</a>
- <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/SHA256SUMS-1.asc">SHA256SUMS-1.asc</a>
- <a href="https://github.com/irahax/Aqua/releases/download/v0.6.1/aqua-public-key.asc">aqua-public-key.asc</a>

First inspect the public key:

~~~sh
gpg --show-keys --with-fingerprint aqua-public-key.asc
~~~

The maintainer's published primary fingerprint is:

~~~text
BC27 C340 2488 7987 53B9 CB7E 3F8A BD67 B359 D374
~~~

Confirm the full fingerprint through a trusted channel independent of the download. Then verify the signed manifest and downloaded files:

~~~sh
gpg --import aqua-public-key.asc
gpg --verify SHA256SUMS-1.asc SHA256SUMS
sha256sum --check SHA256SUMS
~~~

The detached OpenPGP signature authenticates the checksum manifest; the manifest checks the downloaded release artifacts. The current GitHub asset name for the signature is **SHA256SUMS-1.asc**. Never share, upload, or publish a private GPG key.


## <img src="assets/icons/community.svg" width="28" height="28" alt=""> Contributing

Bug reports, documentation fixes, and compatibility testing are welcome. See <a href="CONTRIBUTING.md">CONTRIBUTING.md</a> for the current source-code contribution workflow.

- Read <a href="CONTRIBUTING.md">CONTRIBUTING.md</a> before opening a pull request.
- Review <a href="CHANGELOG.md">CHANGELOG.md</a> for release history.
- Read <a href="SECURITY.md">SECURITY.md</a> before reporting security-sensitive behavior.
- Include test results and keep pull requests focused.

## <img src="assets/icons/info.svg" width="28" height="28" alt=""> Current scope and roadmap

The current priority is to keep the package manager dependable, understandable, and well documented before expanding the surrounding Percent Linux installation experience.

Aqua 0.6.1 does **not** yet provide a GUI, automatic self-updater, rollback snapshots, an Aqua-hosted APT repository, or a full system security audit. Future features should be tracked as planned work until implemented and tested.

## Development: Aqua 0.6.2

The next development snapshot is being prepared separately from the stable 0.6.1 release. It adds five themes (Graphite, Nord, Espresso, Mint, and Dracula), a theme reset command, improved handling of short package-manager error status records, and a dedicated source tree with CI checks.

- [0.6.2 development source](src/)
- [Arch Linux port assessment](docs/ARCH-PORT.md)

Arch support is not implemented or released yet. The Debian package remains APT/dpkg-only.

## License

Aqua source code is licensed under the <a href="LICENSE">MIT License</a>. Third-party software retains its respective license.

---

<p align="center">
  <strong>Made with care by IrahaX in Iran.</strong><br>
  For Percent Linux and the wider Debian-based GNU/Linux community.
</p>

<p align="center">
  <em>Be kind to your packages. Munchy is watching.</em>
</p>
